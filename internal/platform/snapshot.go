// Package platform owns bounded filesystem access, staging and OS-specific operations.
package platform

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

var ErrChanged = errors.New("预检后目标已变化，请重新检查")
var ErrUnsafe = errors.New("路径、文件类型或归属不明确，已保留原件")

// CanonicalDir resolves the root supplied by the operator. Descendants may
// not redirect writes into another scope via symlinks or reparse points.
func CanonicalDir(dir string) (string, error) {
	if dir == "" {
		return "", ErrUnsafe
	}
	p, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	p, err = filepath.EvalSymlinks(p)
	if err != nil {
		return "", err
	}
	if st, err := os.Stat(p); err != nil || !st.IsDir() {
		return "", fmt.Errorf("%w: %s", ErrUnsafe, p)
	}
	return p, nil
}

func Within(dir, p string) bool {
	rel, err := filepath.Rel(dir, p)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

func SafeParents(p string) error {
	if !filepath.IsAbs(p) || filepath.Clean(p) != p || filepath.Dir(p) == p {
		return ErrUnsafe
	}
	// Work from the outside in, so even a dangling link is noticed.
	var chain []string
	for d := filepath.Dir(p); filepath.Dir(d) != d; d = filepath.Dir(d) {
		chain = append(chain, d)
	}
	for i := len(chain) - 1; i >= 0; i-- {
		st, err := os.Lstat(chain[i])
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if !st.IsDir() || redirect(st) {
			return fmt.Errorf("%w: %s", ErrUnsafe, chain[i])
		}
	}
	return nil
}

type Snapshot struct {
	Path  string
	Tree  bool
	Files map[string][]byte // "." for a single file, slash-relative keys for a tree
	nodes map[string]fs.FileInfo
}

func (s Snapshot) Exists() bool  { return s.nodes["."] != nil }
func (s Snapshot) Bytes() []byte { return s.Files["."] }
func (s Snapshot) Mode() fs.FileMode {
	if !s.Exists() {
		return 0
	}
	return s.nodes["."].Mode()
}
func (s Snapshot) Same(t Snapshot) bool {
	return maps.EqualFunc(s.Files, t.Files, bytes.Equal) && maps.EqualFunc(s.nodes, t.nodes, func(a, b fs.FileInfo) bool {
		return os.SameFile(a, b) && a.Mode() == b.Mode()
	})
}

// Capture never follows directory aliases, hard-linked files or special files.
// A tree is one Skill, not the discovery directory that may contain other tools.
func Capture(p string, tree bool) (Snapshot, error) {
	s := Snapshot{Path: p, Tree: tree, Files: map[string][]byte{}, nodes: map[string]fs.FileInfo{}}
	if err := SafeParents(p); err != nil {
		return s, err
	}
	top, err := os.Lstat(p)
	if os.IsNotExist(err) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	if redirect(top) || top.IsDir() != tree || (!tree && !top.Mode().IsRegular()) {
		return s, fmt.Errorf("%w: %s", ErrUnsafe, p)
	}
	root, err := os.OpenRoot(filepath.Dir(p))
	if err != nil {
		return s, err
	}
	defer root.Close()
	base := filepath.Base(p)
	limit := int64(128 << 20)
	if tree {
		limit = 16 << 20
	}
	var visit func(string) error
	visit = func(rel string) error {
		if len(s.nodes) >= 512 || strings.Count(rel, "/") > 12 {
			return ErrUnsafe
		}
		leaf := filepath.Join(base, filepath.FromSlash(rel))
		info, err := root.Lstat(leaf)
		if err != nil {
			return err
		}
		if redirect(info) || (!info.Mode().IsRegular() && !info.IsDir()) {
			return ErrUnsafe
		}
		f, err := root.Open(leaf)
		if err != nil {
			return err
		}
		defer f.Close()
		actual, err := f.Stat()
		if err != nil || !os.SameFile(info, actual) || rel == "." && !os.SameFile(top, actual) {
			return ErrChanged
		}
		s.nodes[rel] = actual
		if actual.IsDir() {
			entries, err := f.ReadDir(513)
			if err != nil && err != io.EOF {
				return err
			}
			if len(entries) == 0 && rel != "." {
				return fmt.Errorf("%w: %s 里有额外的空目录", ErrUnsafe, p)
			}
			for _, d := range entries {
				if err := visit(filepath.ToSlash(filepath.Join(rel, d.Name()))); err != nil {
					return err
				}
			}
			return nil
		}
		if !singleLink(f, actual) || actual.Size() > limit {
			return fmt.Errorf("%w: %s", ErrUnsafe, p)
		}
		data, err := io.ReadAll(io.LimitReader(f, limit+1))
		if err != nil {
			return err
		}
		limit -= int64(len(data))
		if limit < 0 || int64(len(data)) != actual.Size() {
			return ErrChanged
		}
		s.Files[rel] = data
		return nil
	}
	err = visit(".")
	return s, err
}

func (s Snapshot) Recheck() error {
	current, err := Capture(s.Path, s.Tree)
	if err != nil {
		return err
	}
	if !s.Same(current) {
		return fmt.Errorf("%w: %s", ErrChanged, s.Path)
	}
	return nil
}

package platform

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sort"
)

var ErrVerification = errors.New("写入后复核未通过")
var ErrRestored = errors.New("该组文件已恢复到操作前状态")

// Change describes one file or one complete Skill directory. Nil Files means remove.
type Change struct {
	Before Snapshot
	Files  map[string][]byte
	Mode   fs.FileMode
}

func Put(old Snapshot, data []byte, mode fs.FileMode) Change {
	return Change{Before: old, Files: map[string][]byte{".": data}, Mode: mode}
}
func Drop(old Snapshot) Change { return Change{Before: old} }

func (c Change) Check() error {
	if err := c.Before.Recheck(); err != nil {
		return err
	}
	parent := filepath.Dir(c.Before.Path)
	if err := writableAncestor(parent); err != nil {
		return err
	}
	if c.Before.Tree {
		if err := writableAncestor(filepath.Dir(parent)); err != nil {
			return err
		}
	}
	for rel, info := range c.Before.nodes {
		p := filepath.Join(c.Before.Path, filepath.FromSlash(rel))
		if !Owned(p, info) || info.Mode().Perm()&0200 == 0 || info.Mode()&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0 {
			return fmt.Errorf("%w: %s", ErrUnsafe, p)
		}
	}
	return nil
}

// Check where the first new directory or same-volume staging area would
// need to be created, without creating a probe on disk.
func writableAncestor(path string) error {
	for {
		st, err := os.Lstat(path)
		if os.IsNotExist(err) && filepath.Dir(path) != path {
			path = filepath.Dir(path)
			continue
		}
		if err != nil {
			return err
		}
		if !st.IsDir() || redirect(st) {
			return fmt.Errorf("%w: %s", ErrUnsafe, path)
		}
		return canStage(path)
	}
}

type staged struct {
	Change
	dir, next, original string
	written             Snapshot
	switched, keep      bool
}

func ensureDir(dir string, created *[]string) error {
	if st, err := os.Lstat(dir); err == nil {
		if !st.IsDir() || redirect(st) {
			return ErrUnsafe
		}
		return nil
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := ensureDir(filepath.Dir(dir), created); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0755); err != nil {
		return err
	}
	*created = append(*created, dir)
	return nil
}

func (s *staged) prepare(created *[]string) error {
	if err := s.Check(); err != nil {
		return err
	}
	parent := filepath.Dir(s.Before.Path)
	if err := ensureDir(parent, created); err != nil {
		return err
	}
	// The host may recursively discover SKILL.md in ordinary backup directories.
	if s.Before.Tree {
		parent = filepath.Dir(parent)
	}
	var err error
	s.dir, err = os.MkdirTemp(parent, ".evospec-")
	if err != nil {
		return err
	}
	s.next = filepath.Join(s.dir, "new")
	if s.Files != nil {
		if s.Before.Tree {
			if err := os.Mkdir(s.next, 0755); err != nil {
				return err
			}
		}
		for rel, b := range s.Files {
			if !fs.ValidPath(rel) || s.Before.Tree == (rel == ".") {
				return ErrUnsafe
			}
			sub, err := filepath.Localize(rel)
			if err != nil {
				return err
			}
			dst := filepath.Join(s.next, sub)
			if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
				return err
			}
			if err := writeNew(dst, b, s.Mode); err != nil {
				return err
			}
		}
	}
	for rel, info := range s.Before.nodes {
		src := filepath.Join(s.Before.Path, filepath.FromSlash(rel))
		dst := ""
		if s.Files != nil {
			item := filepath.Join(s.next, filepath.FromSlash(rel))
			if _, err := os.Stat(item); err == nil {
				dst = item
			} else if !os.IsNotExist(err) {
				return err
			}
		}
		if err := metadata(src, dst, info); err != nil {
			return fmt.Errorf("无法安全保留 %s 的属性: %w", src, err)
		}
	}
	if s.Files != nil {
		s.written, err = Capture(s.next, s.Before.Tree)
		if err != nil {
			return err
		}
		if !maps.EqualFunc(s.written.Files, s.Files, bytes.Equal) {
			return ErrChanged
		}
	}
	return nil
}

func writeNew(p string, data []byte, mode fs.FileMode) error {
	f, err := os.OpenFile(p, os.O_CREATE|os.O_WRONLY|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	return errors.Join(err, f.Close())
}

// A failed second move must never overwrite a concurrently created target.
func twoMoves(old, next, bak string) (string, error) {
	if err := move(old, bak, false); err != nil {
		return "", err
	}
	if err := move(next, old, false); err != nil {
		if restore := move(bak, old, false); restore != nil {
			return bak, errors.Join(err, restore)
		}
		return "", err
	}
	return bak, nil
}

func (s *staged) install() error {
	if err := s.Before.Recheck(); err != nil {
		return err
	}
	p := s.Before.Path
	backup := filepath.Join(s.dir, "old")
	var err error
	switch {
	case s.Files == nil:
		err = move(p, backup, false)
		if err == nil {
			s.original = backup
		}
	case !s.Before.Exists():
		err = move(s.next, p, false)
	default:
		s.original, err = replace(p, s.next, backup, s.Before.Tree)
	}
	if err != nil {
		if s.original != "" {
			s.keep = true
		}
		return err
	}
	s.switched = true
	s.written.Path = p
	s.written.Tree = s.Before.Tree
	if s.original != "" {
		original := s.Before
		original.Path = s.original
		if err := original.Recheck(); err != nil {
			return err
		}
	}
	return s.written.Recheck()
}

// Restore only while the target is still our exact output. If someone has
// edited either side, never discard the surviving copy to tidy up.
func (s *staged) restore() error {
	if err := s.written.Recheck(); err != nil {
		return err
	}
	if s.original != "" {
		old := s.Before
		old.Path = s.original
		if err := old.Recheck(); err != nil {
			return err
		}
	}
	p := s.Before.Path
	discard := filepath.Join(s.dir, "rejected")
	var err error
	switch {
	case s.Files == nil:
		err = move(s.original, p, false)
	case !s.Before.Exists():
		err = move(p, discard, false)
	default:
		_, err = replace(p, s.original, discard, s.Before.Tree)
	}
	if err != nil {
		return err
	}
	return s.Before.Recheck()
}

// Apply commits a small dependency group. It never moves the discovery
// directory itself. On failure it reports whether any residual writes remain.
func Apply(changes []Change, verify func() error) (changed bool, err error) {
	var work []*staged
	var created []string
	defer func() {
		failed := err != nil
		restored := false
		if failed {
			changed = false
			for i := len(work) - 1; i >= 0; i-- {
				s := work[i]
				if s.switched {
					if e := s.restore(); e != nil {
						s.keep = true
						err = errors.Join(err, fmt.Errorf("无法确认已恢复 %s: %w", s.Before.Path, e))
					} else {
						restored = true
					}
				}
			}
		}
		for _, s := range work {
			if s.dir == "" {
				continue
			}
			if s.keep {
				changed = true
				err = errors.Join(err, fmt.Errorf("已保留恢复材料 %s", s.dir))
			} else if e := os.RemoveAll(s.dir); e != nil {
				changed = true
				err = errors.Join(err, fmt.Errorf("请核实暂存位置 %s: %w", s.dir, e))
			}
		}
		if failed {
			sort.Sort(sort.Reverse(sort.StringSlice(created)))
			for _, p := range created {
				if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
					changed = true
					err = errors.Join(err, e)
				}
			}
			if restored && !changed {
				err = errors.Join(err, ErrRestored)
			}
		}
	}()
	for _, c := range changes {
		s := &staged{Change: c}
		work = append(work, s)
		if err := s.prepare(&created); err != nil {
			return false, err
		}
	}
	for _, s := range work {
		if err := s.install(); err != nil {
			return false, err
		}
		changed = true
	}
	if verify != nil {
		if err := verify(); err != nil {
			return changed, errors.Join(ErrVerification, err)
		}
	}
	for _, s := range work {
		if err := s.written.Recheck(); err != nil {
			return changed, errors.Join(ErrVerification, err)
		}
		if s.original != "" {
			old := s.Before
			old.Path = s.original
			if err := old.Recheck(); err != nil {
				return changed, errors.Join(ErrVerification, err)
			}
		}
	}
	return changed, nil
}

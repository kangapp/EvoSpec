//go:build darwin || linux

package platform

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/unix"
)

func IsTerminal(f *os.File) bool {
	_, err := unix.IoctlGetTermios(int(f.Fd()), terminalAttr)
	return err == nil
}
func redirect(s fs.FileInfo) bool               { return s.Mode()&os.ModeSymlink != 0 }
func singleLink(_ *os.File, s fs.FileInfo) bool { return s.Sys().(*syscall.Stat_t).Nlink == 1 }
func Owned(_ string, s fs.FileInfo) bool        { return int(s.Sys().(*syscall.Stat_t).Uid) == os.Geteuid() }
func Executable(s fs.FileInfo) bool             { return s.Mode().IsRegular() && s.Mode().Perm()&0111 != 0 }

func canStage(path string) error {
	if err := unix.Access(path, unix.W_OK|unix.X_OK); err != nil {
		return &os.PathError{Op: "预检目录权限", Path: path, Err: err}
	}
	return nil
}

func move(a, b string, swap bool) error {
	from, err := os.Open(filepath.Dir(a))
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := os.Open(filepath.Dir(b))
	if err != nil {
		return err
	}
	defer to.Close()
	if err := SafeParents(a); err != nil {
		return err
	}
	if err := SafeParents(b); err != nil {
		return err
	}
	return rename(int(from.Fd()), filepath.Base(a), int(to.Fd()), filepath.Base(b), swap)
}

func replace(old, next, backup string, tree bool) (string, error) {
	err := move(old, next, true)
	if err == nil {
		return next, nil
	}
	if !errors.Is(err, unix.EOPNOTSUPP) && !errors.Is(err, unix.ENOSYS) && !errors.Is(err, unix.EINVAL) {
		return "", err
	}
	return twoMoves(old, next, backup)
}

func metadata(src, dst string, info fs.FileInfo) error {
	if err := safeMetadata(src, info); err != nil {
		return err
	}
	if dst == "" {
		return nil
	}
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	a, err := f.Stat()
	if err != nil || !os.SameFile(a, info) {
		return ErrChanged
	}
	g, err := os.Open(dst)
	if err != nil {
		return err
	}
	defer g.Close()
	b, err := g.Stat()
	if err != nil {
		return err
	}
	orig, copy := a.Sys().(*syscall.Stat_t), b.Sys().(*syscall.Stat_t)
	if orig.Gid != copy.Gid {
		if err := g.Chown(-1, int(orig.Gid)); err != nil {
			return err
		}
	}
	if err := g.Chmod(info.Mode().Perm()); err != nil {
		return err
	}
	fd := int(f.Fd())
	size, err := unix.Flistxattr(fd, nil)
	if errors.Is(err, unix.ENOTSUP) {
		return nil
	}
	if err != nil {
		return err
	}
	if size == 0 {
		return nil
	}
	keys := make([]byte, size)
	size, err = unix.Flistxattr(fd, keys)
	if err != nil {
		return err
	}
	for _, k := range bytes.Split(keys[:size], []byte{0}) {
		if len(k) == 0 {
			continue
		}
		key := string(k)
		n, err := unix.Fgetxattr(fd, key, nil)
		if err != nil || n > 16<<20 {
			return fmt.Errorf("无法安全复制扩展属性 %q", key)
		}
		value := make([]byte, n)
		if n > 0 {
			if count, err := unix.Fgetxattr(fd, key, value); err != nil || count != n {
				return ErrChanged
			}
		}
		if err := unix.Fsetxattr(int(g.Fd()), key, value, 0); err != nil {
			return fmt.Errorf("保留扩展属性 %q: %w", key, err)
		}
	}
	return nil
}

package platform

import (
	"bytes"
	"io/fs"
	"os/exec"
	"syscall"

	"golang.org/x/sys/unix"
)

const terminalAttr = unix.TIOCGETA

func rename(from int, a string, to int, b string, swap bool) error {
	flag := uint32(unix.RENAME_EXCL)
	if swap {
		flag = unix.RENAME_SWAP
	}
	return unix.RenameatxNp(from, a, to, b, flag)
}

func safeMetadata(p string, s fs.FileInfo) error {
	// Darwin ACLs are not returned by listxattr. Ask the system tool only
	// about this path, without invoking the shell or evaluating user input.
	if s.Sys().(*syscall.Stat_t).Flags != 0 {
		return ErrUnsafe
	}
	cmd := exec.Command("/bin/ls", "-ldne", p)
	cmd.Env = []string{"LC_ALL=C"}
	out, err := cmd.Output()
	if err != nil || bytes.Count(out, []byte("\n")) != 1 {
		return ErrUnsafe
	}
	return nil
}

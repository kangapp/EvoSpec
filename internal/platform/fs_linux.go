package platform

import (
	"golang.org/x/sys/unix"
	"io/fs"
)

const terminalAttr = unix.TCGETS

func rename(from int, a string, to int, b string, swap bool) error {
	flag := uint(unix.RENAME_NOREPLACE)
	if swap {
		flag = unix.RENAME_EXCHANGE
	}
	return unix.Renameat2(from, a, to, b, flag)
}

// Linux POSIX access ACLs are included in the list of extended attributes.
func safeMetadata(_ string, _ fs.FileInfo) error { return nil }

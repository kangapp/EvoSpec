//go:build darwin || linux

package platform

import (
	"golang.org/x/sys/unix"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPreserveAttributes(t *testing.T) {
	path := filepath.Join(tmp(t), "with-metadata")
	key := "user.evospec.test"
	if runtime.GOOS == "darwin" {
		key = "org.evospec.test"
	}
	if err := os.WriteFile(path, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := unix.Setxattr(path, key, []byte("keep"), 0); err != nil {
		t.Skip(err)
	}
	if _, err := Apply([]Change{Put(snapshot(t, path, false), []byte("new"), 0644)}, nil); err != nil {
		t.Fatal(err)
	}
	v := make([]byte, 10)
	n, err := unix.Getxattr(path, key, v)
	if err != nil || string(v[:n]) != "keep" {
		t.Fatal(err)
	}
}

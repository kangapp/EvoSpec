//go:build unix

package knowledge

import (
	"fmt"
	"io"
	"os"
	"syscall"
)

func (c *checker) readPhysical(physical string) ([]byte, error) {
	f, err := c.root.OpenFile(physical, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("打开后不是普通文件")
	}
	return io.ReadAll(f)
}

func (c *checker) openPhysicalDir(physical string) (*os.File, error) {
	f, err := c.root.OpenFile(physical, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.IsDir() {
		f.Close()
		return nil, fmt.Errorf("不是目录")
	}
	return f, nil
}

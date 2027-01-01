package platform

import (
	"io/fs"
	"os"
	"runtime"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func IsTerminal(f *os.File) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(f.Fd()), &mode) == nil
}
func redirect(s fs.FileInfo) bool {
	data, ok := s.Sys().(*syscall.Win32FileAttributeData)
	return !ok || data.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0
}
func singleLink(f *os.File, _ fs.FileInfo) bool {
	var info windows.ByHandleFileInformation
	return windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info) == nil && info.NumberOfLinks == 1
}
func tokenOwnerSID(token windows.Token) (*windows.SID, []byte, error) {
	var n uint32
	err := windows.GetTokenInformation(token, windows.TokenOwner, nil, 0, &n)
	if err != windows.ERROR_INSUFFICIENT_BUFFER || n < uint32(unsafe.Sizeof((*windows.SID)(nil))) {
		return nil, nil, err
	}
	buf := make([]byte, n)
	if err := windows.GetTokenInformation(token, windows.TokenOwner, &buf[0], n, &n); err != nil {
		return nil, nil, err
	}
	return *(**windows.SID)(unsafe.Pointer(&buf[0])), buf, nil
}

func Owned(p string, _ fs.FileInfo) bool {
	desc, err := windows.GetNamedSecurityInfo(p, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return false
	}
	owner, _, err := desc.Owner()
	if err != nil || owner == nil {
		return false
	}
	token := windows.GetCurrentProcessToken()
	if user, err := token.GetTokenUser(); err == nil && user != nil && owner.Equals(user.User.Sid) {
		return true
	}
	// Elevated processes on Windows create files owned by TokenOwner (e.g., BUILTIN\Administrators).
	defOwner, buf, err := tokenOwnerSID(token)
	ok := err == nil && defOwner != nil && owner.Equals(defOwner)
	runtime.KeepAlive(buf)
	return ok
}
func Executable(s fs.FileInfo) bool { return s.Mode().IsRegular() }
func canStage(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	// For directories these access bits mean add file and add subdirectory.
	h, err := windows.CreateFile(p, windows.FILE_WRITE_DATA|windows.FILE_APPEND_DATA, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return &os.PathError{Op: "预检目录权限", Path: path, Err: err}
	}
	return windows.CloseHandle(h)
}
func move(a, b string, swap bool) error {
	if swap {
		return windows.ERROR_NOT_SUPPORTED
	}
	if err := SafeParents(a); err != nil {
		return err
	}
	if err := SafeParents(b); err != nil {
		return err
	}
	x, err := windows.UTF16PtrFromString(a)
	if err != nil {
		return err
	}
	y, err := windows.UTF16PtrFromString(b)
	if err != nil {
		return err
	}
	return windows.MoveFileEx(x, y, windows.MOVEFILE_WRITE_THROUGH)
}

var replaceFile = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReplaceFileW")

func replace(old, next, backup string, tree bool) (string, error) {
	if tree {
		return twoMoves(old, next, backup)
	}
	x, err := windows.UTF16PtrFromString(old)
	if err != nil {
		return "", err
	}
	y, err := windows.UTF16PtrFromString(next)
	if err != nil {
		return "", err
	}
	z, err := windows.UTF16PtrFromString(backup)
	if err != nil {
		return "", err
	}
	// Do not suppress ACL or attribute merge failures.
	ok, _, err := replaceFile.Call(uintptr(unsafe.Pointer(x)), uintptr(unsafe.Pointer(y)), uintptr(unsafe.Pointer(z)), 0, 0, 0)
	if ok == 0 {
		if _, exists := os.Lstat(backup); !os.IsNotExist(exists) {
			return backup, err
		}
		return "", err
	}
	return backup, nil
}

func metadata(src, dst string, info fs.FileInfo) error {
	if dst == "" {
		return nil
	}
	sd, err := windows.GetNamedSecurityInfo(src, windows.SE_FILE_OBJECT, windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	control, _, err := sd.Control()
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	if acl == nil {
		return ErrUnsafe
	}
	flags := windows.SECURITY_INFORMATION(windows.DACL_SECURITY_INFORMATION)
	if control&windows.SE_DACL_PROTECTED != 0 {
		flags |= windows.PROTECTED_DACL_SECURITY_INFORMATION
	}
	return windows.SetNamedSecurityInfo(dst, windows.SE_FILE_OBJECT, flags, nil, nil, acl, nil)
}

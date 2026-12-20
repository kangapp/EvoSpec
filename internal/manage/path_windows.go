package manage

import (
	"fmt"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"evospec/internal/platform"
	"evospec/resources"
)

const registryPath = `HKCU\Environment\Path`

type winPath struct {
	value string
	kind  uint32
}

func readPath() (winPath, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE)
	if err != nil {
		return winPath{}, err
	}
	defer key.Close()
	v, k, err := key.GetStringValue("Path")
	if err == registry.ErrNotExist {
		return winPath{}, nil
	}
	if err != nil {
		return winPath{}, err
	}
	if k != registry.SZ && k != registry.EXPAND_SZ {
		return winPath{}, platform.ErrUnsafe
	}
	return winPath{v, k}, nil
}

var broadcast = windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")

func setPath(before, after winPath) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, "Environment", registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if current, err := readPath(); err != nil || current != before {
		return platform.ErrChanged
	}
	switch after.kind {
	case 0:
		err = key.DeleteValue("Path")
	case registry.EXPAND_SZ:
		err = key.SetExpandStringValue("Path", after.value)
	case registry.SZ:
		err = key.SetStringValue("Path", after.value)
	default:
		return platform.ErrUnsafe
	}
	if err != nil {
		return err
	}
	check, err := readPath()
	if err != nil || check != after {
		return platform.ErrChanged
	}
	env, _ := windows.UTF16PtrFromString("Environment")
	// HWND_BROADCAST, WM_SETTINGCHANGE, SMTO_ABORTIFHUNG
	_, _, _ = broadcast.Call(0xffff, 0x1a, 0, uintptr(unsafe.Pointer(env)), 2, 1000, 0)
	return nil
}

func pathHash(p winPath) string {
	return resources.Hash([]byte(fmt.Sprintf("%d\n%s", p.kind, p.value)))
}
func pathIntact(r pathRecord, dir, home string) bool {
	current, err := readPath()
	return err == nil && r.Location == registryPath && (r.Sep == 0 || r.Sep == 1) &&
		pathHash(current) == r.Digest && strings.HasSuffix(current.value, strings.Repeat(";", r.Sep)+dir)
}
func (p *Plan) configurePath(s *step, r *installRecord, dir string, remove bool) error {
	if strings.ContainsAny(dir, "%\";\r\n") {
		return platform.ErrUnsafe
	}
	before, err := readPath()
	if err != nil {
		return err
	}
	next := before
	if remove {
		if !pathIntact(*r.Path, dir, p.env.Home) {
			return platform.ErrChanged
		}
		next.value = strings.TrimSuffix(before.value, strings.Repeat(";", r.Path.Sep)+dir)
		if r.Path.Created {
			if next.value != "" {
				return platform.ErrUnsafe
			}
			next.kind = 0
		}
		s.Summary += "，清理独立的个人 Path 入口"
	} else {
		for _, raw := range filepath.SplitList(before.value) {
			if before.kind == registry.EXPAND_SZ {
				raw, err = registry.ExpandString(raw)
				if err != nil {
					return err
				}
			}
			if samePath(filepath.Clean(raw), dir) {
				p.warn("用户 Path 已含此项，需重开终端核实")
				return nil
			}
		}
		sep := 0
		if next.value != "" && !strings.HasSuffix(next.value, ";") {
			sep = 1
		}
		if next.kind == 0 {
			next.kind = registry.EXPAND_SZ
		}
		next.value += strings.Repeat(";", sep) + dir
		if len([]rune(next.value)) > 32766 {
			return fmt.Errorf("用户 Path 过长")
		}
		r.Path = &pathRecord{Location: registryPath, Digest: pathHash(next), Created: before.kind == 0, Sep: sep}
		s.Summary += "，追加 " + registryPath + " 中的一个元素"
		if p.o.Diff {
			s.Diff = "+ " + dir
		}
	}
	// Last operation of the group. Never reconstruct HKCU from the merged
	// process PATH, or undo a later edit made by another program.
	attempted := false
	s.verify = func() error { attempted = true; return setPath(before, next) }
	s.rollback = func() error {
		if !attempted {
			return nil
		}
		now, err := readPath()
		if err != nil {
			return err
		}
		if now == before {
			return nil
		}
		if now != next {
			return platform.ErrChanged
		}
		return setPath(next, before)
	}
	return nil
}

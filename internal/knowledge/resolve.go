package knowledge

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const maxResolveSteps = 256

type resolvedPath struct {
	Physical string
	Info     fs.FileInfo
	Kind     pathKind
	Why      string
}

// resolvePOSIX walks rel with POSIX semantics: expand a symlink immediately,
// then apply later ".." against the resolved directory, staying inside Root.
func (c *checker) resolvePOSIX(rel string) resolvedPath {
	rel = filepath.ToSlash(rel)
	if filepath.IsAbs(rel) || strings.HasPrefix(rel, "/") {
		return resolvedPath{Kind: pathUnsafe, Why: "路径指向项目根之外"}
	}
	stack := []string{}
	remain := splitPath(rel)
	steps := 0
	seen := map[string]int{}
	for len(remain) > 0 {
		steps++
		if steps > maxResolveSteps {
			return resolvedPath{Kind: pathUnsafe, Why: "符号链接解析步数过多"}
		}
		part := remain[0]
		remain = remain[1:]
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			if len(stack) == 0 {
				return resolvedPath{Kind: pathUnsafe, Why: "路径指向项目根之外"}
			}
			stack = stack[:len(stack)-1]
			continue
		}
		cur := joinStack(stack, part)
		info, err := c.root.Lstat(cur)
		if err != nil {
			if os.IsNotExist(err) {
				return resolvedPath{Kind: pathMissing}
			}
			return resolvedPath{Kind: pathUnsafe, Why: "无法读取路径：" + err.Error()}
		}
		if info.Mode()&os.ModeSymlink != 0 {
			seen[cur]++
			if seen[cur] > 40 {
				return resolvedPath{Kind: pathUnsafe, Why: "符号链接形成循环"}
			}
			target, err := c.root.Readlink(cur)
			if err != nil {
				return resolvedPath{Kind: pathUnsafe, Why: "无法读取符号链接"}
			}
			if filepath.IsAbs(target) || strings.HasPrefix(filepath.ToSlash(target), "/") {
				return resolvedPath{Kind: pathUnsafe, Why: "符号链接指向绝对路径，可能逃逸项目根"}
			}
			remain = append(splitPath(target), remain...)
			continue
		}
		if len(remain) > 0 && !info.IsDir() {
			return resolvedPath{Kind: pathMissing}
		}
		stack = append(stack, part)
	}
	physical := joinStack(stack, "")
	if physical == "" {
		physical = "."
	}
	info, err := c.root.Lstat(physical)
	if err != nil {
		if os.IsNotExist(err) {
			return resolvedPath{Kind: pathMissing}
		}
		return resolvedPath{Kind: pathUnsafe, Why: "无法读取路径：" + err.Error()}
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return resolvedPath{Kind: pathUnsafe, Why: "符号链接无法在项目根内解析"}
	}
	switch {
	case info.Mode().IsRegular():
		return resolvedPath{Physical: physical, Info: info, Kind: pathRegular}
	case info.IsDir():
		return resolvedPath{Physical: physical, Info: info, Kind: pathDir}
	default:
		return resolvedPath{Physical: physical, Info: info, Kind: pathUnsafe, Why: "特殊文件，不是普通文件或目录"}
	}
}

func splitPath(p string) []string {
	p = filepath.ToSlash(p)
	if p == "" || p == "." {
		return nil
	}
	return strings.Split(p, "/")
}

func joinStack(stack []string, part string) string {
	out := strings.Join(stack, "/")
	if part == "" {
		return out
	}
	if out == "" {
		return part
	}
	return out + "/" + part
}

func logicalJoin(base, rel string) string {
	base = filepath.ToSlash(base)
	rel = filepath.ToSlash(rel)
	if rel == "" {
		return base
	}
	if base == "" || base == "." {
		return rel
	}
	return base + "/" + rel
}

func parentLogical(rel string) string {
	rel = filepath.ToSlash(rel)
	i := strings.LastIndex(rel, "/")
	if i < 0 {
		return "."
	}
	if i == 0 {
		return "."
	}
	return rel[:i]
}

func (c *checker) classifyPath(rel string) (pathKind, string) {
	got := c.resolvePOSIX(rel)
	return got.Kind, got.Why
}

func (r resolvedPath) err() error {
	if r.Why != "" {
		return fmt.Errorf("%s", r.Why)
	}
	return fmt.Errorf("不是可安全读取的普通文件")
}

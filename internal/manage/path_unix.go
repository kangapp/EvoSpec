//go:build darwin || linux

package manage

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"evospec/internal/platform"
	"evospec/resources"
)

const pathStart = "# >>> evospec PATH >>>"
const pathEnd = "# <<< evospec PATH <<<"

func startup(home string) (string, error) {
	shell := os.Getenv("SHELL")
	if !filepath.IsAbs(shell) {
		return "", fmt.Errorf("无法确定实际登录 Shell")
	}
	switch filepath.Base(shell) {
	case "zsh":
		root := os.Getenv("ZDOTDIR")
		if root == "" {
			root = home
		}
		if !filepath.IsAbs(root) || !platform.Within(home, root) {
			return "", platform.ErrUnsafe
		}
		return filepath.Join(root, ".zshrc"), nil
	case "bash":
		return filepath.Join(home, ".bashrc"), nil
	}
	return "", fmt.Errorf("当前 Shell 请手动配置 PATH")
}

func snippet(dir string, sep int) []byte {
	quoted := "'" + strings.ReplaceAll(dir, "'", "'\\''") + "'"
	return []byte(strings.Repeat("\n", sep) + pathStart + "\n" +
		"case \":${PATH-}:\" in\n" +
		"  *:" + quoted + ":*) ;;\n" +
		"  *) export PATH=\"${PATH:+$PATH:}\"" + quoted + " ;;\n" +
		"esac\n" + pathEnd + "\n")
}

func pathIntact(r pathRecord, dir, home string) bool {
	path, err := startup(home)
	if err != nil || path != r.Location || r.Sep < 0 || r.Sep > 2 {
		return false
	}
	file, err := platform.Capture(path, false)
	if err != nil || !file.Exists() {
		return false
	}
	fragment := snippet(dir, r.Sep)
	b := file.Bytes()
	return resources.Hash(fragment) == r.Digest && bytes.Count(b, fragment) == 1 &&
		bytes.Count(b, []byte(pathStart)) == 1 && bytes.Count(b, []byte(pathEnd)) == 1 &&
		(r.Sep > 0 || bytes.HasPrefix(b, fragment) || bytes.Contains(b, append([]byte("\n"), fragment...)))
}

func (p *Plan) configurePath(s *step, r *installRecord, dir string, remove bool) error {
	path, err := startup(p.env.Home)
	if err != nil {
		return err
	}
	if strings.IndexFunc(dir, unicode.IsControl) >= 0 || !utf8.ValidString(dir) {
		return platform.ErrUnsafe
	}
	file, err := platform.Capture(path, false)
	if err != nil {
		return err
	}
	b := file.Bytes()
	if remove {
		if !pathIntact(*r.Path, dir, p.env.Home) {
			return platform.ErrChanged
		}
		fragment := snippet(dir, r.Path.Sep)
		prefix, suffix, ok := bytes.Cut(b, fragment)
		if !ok {
			return platform.ErrChanged
		}
		var gap []byte
		if r.Path.Sep > 0 && joinsLines(prefix, suffix) {
			gap = []byte("\n")
		}
		next := bytes.Replace(b, fragment, gap, 1)
		if r.Path.Created && len(next) == 0 {
			s.writes = append(s.writes, platform.Drop(file))
		} else {
			s.writes = append(s.writes, platform.Put(file, next, 0600))
		}
		s.Summary += "，移除专属 PATH 片段 " + path
		return nil
	}
	if !utf8.Valid(b) || bytes.ContainsAny(b, "\x00\r") || bytes.Contains(b, []byte(pathStart)) || bytes.Contains(b, []byte(pathEnd)) ||
		bytes.Contains(b, []byte(dir)) || bytes.HasSuffix(bytes.TrimSpace(b), []byte("\\")) {
		return fmt.Errorf("已有启动文件存在重复内容、续行或不可识别的配置，未改写 %s", path)
	}
	sep := 0
	if len(b) > 0 && !bytes.HasSuffix(b, []byte("\n")) {
		sep = 1
	}
	fragment := snippet(dir, sep)
	r.Path = &pathRecord{Location: path, Created: !file.Exists(), Digest: resources.Hash(fragment), Sep: sep}
	s.writes = append(s.writes, platform.Put(file, append(bytes.Clone(b), fragment...), 0600))
	s.Summary += "，在 " + path + " 末尾追加可辨识的用户 PATH 片段"
	if filepath.Base(path) == ".bashrc" {
		p.warn("仅配置交互式 Bash 的 .bashrc，登录终端是否读取仍需核实")
	}
	if p.o.Diff {
		s.Diff = string(fragment)
	}
	return nil
}

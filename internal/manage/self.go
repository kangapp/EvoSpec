package manage

import (
	"bytes"
	"context"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"evospec/internal/hosts"
	"evospec/internal/platform"
	"evospec/resources"
)

type installRecord struct {
	Format  int         `json:"format"`
	Source  string      `json:"source"`
	Target  string      `json:"target"`
	Version string      `json:"version"`
	Digest  string      `json:"sha256"`
	Created []string    `json:"created,omitempty"`
	Path    *pathRecord `json:"path,omitempty"`
}

type pathRecord struct {
	Location string `json:"location"`
	Digest   string `json:"sha256"`
	Created  bool   `json:"created,omitempty"`
	Sep      int    `json:"separator,omitempty"`
}

func (r installRecord) encode() []byte {
	b, _ := json.MarshalIndent(r, "", "  ")
	return append(b, '\n')
}

func VersionLine() string {
	return "evospec " + resources.Version + " " + runtime.GOOS + "/" + runtime.GOARCH
}

func binaryName() string {
	if runtime.GOOS == "windows" {
		return "evospec.exe"
	}
	return "evospec"
}

func userDirs(home string) (string, string) {
	var data, conf string
	switch runtime.GOOS {
	case "darwin":
		data = filepath.Join(home, "Library", "Application Support", "EvoSpec")
		conf = data
	case "windows":
		local := os.Getenv("LOCALAPPDATA")
		if !filepath.IsAbs(local) {
			return "", ""
		}
		data = filepath.Join(local, "EvoSpec")
		conf = data
	case "linux":
		x := os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(x) {
			x = filepath.Join(home, ".local", "share")
		}
		data = filepath.Join(x, "evospec")
		x = os.Getenv("XDG_CONFIG_HOME")
		if !filepath.IsAbs(x) {
			x = filepath.Join(home, ".config")
		}
		conf = filepath.Join(x, "evospec")
	}
	return filepath.Join(data, "bin"), filepath.Join(conf, "install.json")
}

func ownedDir(dir string) bool {
	st, err := os.Lstat(dir)
	return err == nil && st.IsDir() && platform.Owned(dir, st) &&
		(runtime.GOOS == "windows" || st.Mode().Perm()&0722 == 0700) &&
		platform.SafeParents(filepath.Join(dir, binaryName())) == nil
}

func safeLocation(home, project, dir string) bool {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir || dir == home || filepath.Dir(dir) == dir ||
		project != "" && platform.Within(project, dir) || strings.ContainsAny(dir, "\r\n\x00"+string(os.PathListSeparator)) {
		return false
	}
	parent := dir
	for !hosts.Exists(parent) && filepath.Dir(parent) != parent {
		parent = filepath.Dir(parent)
	}
	if !ownedDir(parent) {
		return false
	}
	// A directory that is writable only by this user can still be replaced
	// from a public parent. Sticky system temp roots are handled by the OS.
	if runtime.GOOS != "windows" {
		for d := parent; d != home && filepath.Dir(d) != d; d = filepath.Dir(d) {
			st, err := os.Lstat(d)
			if err != nil || st.Mode().Perm()&0022 != 0 && st.Mode()&os.ModeSticky == 0 {
				return false
			}
		}
	}
	return true
}

func suitableBin(home, project, dir string) bool {
	if !platform.Within(home, dir) || !ownedDir(dir) || !safeLocation(home, project, dir) {
		return false
	}
	for _, key := range []string{"VIRTUAL_ENV", "CONDA_PREFIX"} {
		if prefix := os.Getenv(key); filepath.IsAbs(prefix) && platform.Within(prefix, dir) {
			return false
		}
	}
	return true
}

func samePath(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	if a == b || runtime.GOOS == "windows" && strings.EqualFold(a, b) {
		return true
	}
	x, err := os.Stat(a)
	if err != nil {
		return false
	}
	y, err := os.Stat(b)
	return err == nil && os.SameFile(x, y)
}

func pathDirs() []string {
	var dirs []string
	for _, p := range filepath.SplitList(os.Getenv("PATH")) {
		if filepath.IsAbs(p) {
			dirs = append(dirs, filepath.Clean(p))
		}
	}
	return Unique(dirs)
}

func visiblePrograms(dirs []string) []string {
	var found []string
	for _, d := range dirs {
		names := []string{binaryName()}
		if runtime.GOOS == "windows" {
			names = []string{"evospec.com", "evospec.exe", "evospec.bat", "evospec.cmd"}
		}
		for _, name := range names {
			p := filepath.Join(d, name)
			if st, err := os.Stat(p); err == nil && platform.Executable(st) {
				found = append(found, p)
			}
		}
	}
	return found
}

func dedicatedDirs(dir, defaultDir, record string) []string {
	dirs := []string{filepath.Dir(record)}
	if dir == defaultDir {
		dirs = append(dirs, defaultDir, filepath.Dir(defaultDir))
	}
	dirs = Unique(dirs)
	slices.SortFunc(dirs, func(a, b string) int { return len(b) - len(a) })
	return dirs
}

// Only paths re-derived from the operator's environment can be cleaned.
func cleanEmpty(created []string) []string {
	var warnings []string
	for _, d := range created {
		if ownedDir(d) {
			entries, err := os.ReadDir(d)
			if err == nil && len(entries) == 0 {
				if err = os.Remove(d); err != nil {
					warnings = append(warnings, "已保留目录 "+d)
				}
			}
		}
	}
	return warnings
}

func parseRecord(b []byte, home, project, defaultDir, record string) (installRecord, error) {
	var r installRecord
	if err := json.Unmarshal(b, &r); err != nil || r.Format != 1 || r.Source != "evospec-self" ||
		!resources.ValidVersion(r.Version) || filepath.Base(r.Target) != binaryName() ||
		!safeLocation(home, project, filepath.Dir(r.Target)) || filepath.Clean(r.Target) != r.Target ||
		!bytes.Equal(b, r.encode()) {
		return r, fmt.Errorf("安装记录格式或归属不明，未使用其中的路径")
	}
	allowed := dedicatedDirs(filepath.Dir(r.Target), defaultDir, record)
	for _, d := range r.Created {
		if !slices.Contains(allowed, d) {
			return r, platform.ErrUnsafe
		}
	}
	return r, nil
}

func checkOwnedBinary(snapshot platform.Snapshot, r installRecord) error {
	if !snapshot.Exists() || resources.Hash(snapshot.Bytes()) != r.Digest {
		return fmt.Errorf("已记录的程序缺失或被修改，未覆盖或删除")
	}
	info, err := buildinfo.Read(bytes.NewReader(snapshot.Bytes()))
	if err != nil || info.Path != "evospec/cmd/evospec" {
		return fmt.Errorf("无法验证此程序的构建来源")
	}
	return nil
}

func verifyStart(target, digest string) error {
	bin, err := platform.Capture(target, false)
	if err != nil || resources.Hash(bin.Bytes()) != digest {
		return platform.ErrChanged
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, target, "--version")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("新入口启动失败 %w", err)
	}
	if strings.TrimSpace(string(out)) != VersionLine() {
		return fmt.Errorf("程序自报版本与预期不符")
	}
	return nil
}

func (p *Plan) self() {
	o, e := p.o, p.env
	binDir, recordPath := userDirs(e.Home)
	current, err := os.Executable()
	if err != nil {
		p.add("cli", hosts.User, "", "").block("TARGET_REQUIRED", err.Error())
		return
	}
	current, err = filepath.EvalSymlinks(current)
	if err != nil {
		p.add("cli", hosts.User, "", "").block("TARGET_REQUIRED", err.Error())
		return
	}
	dirs := pathDirs()
	hits := visiblePrograms(dirs)
	check := o.Operation == "check"
	install := o.Operation == "install" || o.PersonalCLI
	remove := o.Operation == "uninstall"
	prior := slices.Clone(p.steps)
	s := p.add("cli", hosts.User, "", current)
	s.Version = resources.Version
	s.State = "portable"
	s.Summary = "当前程序 " + current
	if len(hits) > 0 {
		s.Summary += "，PATH 首个候选 " + hits[0]
	} else {
		s.Summary += "，PATH 中未发现 evospec"
	}
	if len(hits) > 1 {
		p.warn("PATH 中有多个候选 " + strings.Join(hits, "、"))
	}
	if remove && o.Object == "" {
		s.deps = prior
	}
	fail := func(code, msg string) {
		s.State = "conflict"
		if check {
			p.warn(msg)
			return
		}
		s.block(code, msg, "保留现场，核实安装来源和路径后重试")
	}
	if recordPath == "" || !safeLocation(e.Home, e.Project, filepath.Dir(recordPath)) {
		fail("TARGET_REQUIRED", "无法确定独立的用户级安装记录位置")
		return
	}
	record, err := platform.Capture(recordPath, false)
	if err != nil {
		fail("OWNERSHIP_UNKNOWN", err.Error())
		return
	}
	if !record.Exists() {
		for _, program := range append(hits, current) {
			dir := filepath.Dir(program)
			if dir == "/opt/homebrew/bin" || dir == "/usr/local/bin" ||
				strings.HasPrefix(dir, "/opt/homebrew/Cellar/") || strings.HasPrefix(dir, "/usr/local/Cellar/") {
				p.warn("未发现 install.json，" + program + " 可能来自包管理器，请优先通过原包管理器（如 Homebrew）更新或卸载")
				break
			}
		}
	}
	var r installRecord
	if record.Exists() {
		r, err = parseRecord(record.Bytes(), e.Home, e.Project, binDir, recordPath)
		if err != nil {
			fail("OWNERSHIP_UNKNOWN", err.Error())
			return
		}
		s.Path = r.Target
		s.Version = r.Version
		s.installed = r.Version
		s.State = "installed"
		s.Summary += fmt.Sprintf("，自安装 %s %s", r.Version, r.Target)
	} else if !install {
		s.goal = false
		s.Summary += "，没有自管理安装记录，保留便携或外部程序"
		if len(hits) > 0 {
			p.warn("未接管 " + hits[0] + "，请按原安装渠道管理")
		}
		return
	}
	dir := filepath.Dir(r.Target)
	if o.Dir != "" {
		dir, err = filepath.Abs(o.Dir)
		if err != nil {
			fail("TARGET_REQUIRED", err.Error())
			return
		}
		if record.Exists() && !samePath(dir, filepath.Dir(r.Target)) {
			fail("INSTALL_CONFLICT", "已有自安装记录，变更位置前请先核实或单独卸载原安装")
			return
		}
	} else if !record.Exists() {
		dir = binDir
		for _, d := range dirs {
			if suitableBin(e.Home, e.Project, d) {
				dir = d
				break
			}
		}
	}
	if !safeLocation(e.Home, e.Project, dir) {
		fail("TARGET_REQUIRED", "请选择项目外、仅本人可写的独立目录")
		return
	}
	target := filepath.Join(dir, binaryName())
	s.Path = target
	old, err := platform.Capture(target, false)
	if err != nil {
		fail("OWNERSHIP_UNKNOWN", err.Error())
		return
	}
	if record.Exists() {
		if err := checkOwnedBinary(old, r); err != nil {
			fail("OWNERSHIP_UNKNOWN", err.Error())
			return
		}
	} else if old.Exists() {
		fail("OWNERSHIP_UNKNOWN", "同名程序不归本安装管理，保留 "+target)
		return
	}
	if len(hits) > 0 && !samePath(hits[0], target) {
		p.warn("已有命令优先解析到 " + hits[0] + "，请按原渠道管理或用完整路径 " + target)
		if install && !record.Exists() {
			first := slices.Index(dirs, filepath.Dir(hits[0]))
			priority := slices.IndexFunc(dirs, func(d string) bool { return samePath(d, dir) })
			if o.Dir == "" || o.Path != "skip" || priority >= 0 && priority < first {
				s.block("COMMAND_CONFLICT", "安装可能改变现有命令的优先级", "按原渠道管理", "指定 PATH 之外的独立 --dir 和 --path skip")
				return
			}
		}
	}
	if check {
		if r.Path != nil && !pathIntact(*r.Path, dir, e.Home) {
			p.warn("原 PATH 配置已变化，请核实后续终端的解析位置")
		}
		if len(hits) == 0 {
			p.warn("当前终端可用完整路径 " + target + "，新终端解析待验证")
		}
		return
	}
	if record.Exists() && resources.Compare(r.Version, resources.Version) > 0 {
		fail("VERSION_NEWER", "保留较新版 CLI，请使用匹配的程序")
		return
	}
	if remove {
		if runtime.GOOS == "windows" && samePath(current, target) {
			s.block("BINARY_IN_USE", "Windows 当前程序可能仍被占用", "退出后，从同版便携程序执行 uninstall cli")
			return
		}
		s.done = "removed"
		s.Summary = "仅移除自安装程序及安装记录，保留便携原件"
		if r.Path != nil {
			entries, err := os.ReadDir(dir)
			if dir == binDir && err == nil && len(entries) == 1 && entries[0].Name() == binaryName() && pathIntact(*r.Path, dir, e.Home) {
				if err := p.configurePath(s, &r, dir, true); err != nil {
					fail("PATH_CONFLICT", err.Error())
					return
				}
			} else {
				p.warn("PATH 条目已改动、仍可能被使用或位于公共目录，已保留 " + r.Path.Location)
			}
		}
		s.writes = append(s.writes, platform.Drop(record), platform.Drop(old))
		s.after = func() []string { return cleanEmpty(r.Created) }
		return
	}
	if install && record.Exists() && r.Version != resources.Version {
		s.block("VERSION_CONFLICT", "已有不同版本的自管理程序", "使用已核实的目标版本执行 update cli")
		return
	}
	source, err := platform.Capture(current, false)
	if err != nil {
		fail("OWNERSHIP_UNKNOWN", err.Error())
		return
	}
	digest := resources.Hash(source.Bytes())
	if record.Exists() && r.Version == resources.Version && digest != r.Digest {
		fail("VERSION_CONFLICT", "同版本的程序字节不同，保留原安装")
		return
	}
	if !record.Exists() {
		r = installRecord{Format: 1, Source: "evospec-self", Target: target}
		for _, d := range dedicatedDirs(dir, binDir, recordPath) {
			if !hosts.Exists(d) {
				r.Created = append(r.Created, d)
			}
		}
	}
	s.done = "updated"
	s.Summary = "更新个人程序，用完整路径核实版本"
	if !old.Exists() {
		s.done = "created"
		s.Summary = "安装个人程序并记录归属"
	}
	if o.Operation == "update" && r.Digest != digest {
		p.guardCLI(s, r, digest)
		if s.issue != nil {
			return
		}
	}
	r.Digest = digest
	r.Version = resources.Version
	s.Version = r.Version
	if !old.Exists() || resources.Hash(old.Bytes()) != digest {
		s.writes = append(s.writes, platform.Put(old, source.Bytes(), 0755))
	} else {
		s.Summary = "个人程序已为目标版本"
	}
	if install && !slices.ContainsFunc(dirs, func(d string) bool { return samePath(d, dir) }) {
		switch {
		case r.Path != nil && pathIntact(*r.Path, dir, e.Home):
			p.warn("用户配置已含目标路径，重开终端后核实 evospec --version")
		case o.Path == "skip":
			p.warn("保留 PATH，使用完整路径 " + target)
		case r.Path != nil:
			fail("PATH_CONFLICT", "已有 PATH 记录与配置不一致，未覆盖人工改动")
			return
		case o.Path == "":
			s.block("PATH_CHOICE", "个人安装目录尚不在 PATH，请选择是否允许追加用户配置", "--path add", "--path skip")
			return
		default:
			if err := p.configurePath(s, &r, dir, false); err != nil {
				s.block("PATH_CONFLICT", err.Error(), "用 --path skip 保留现状，改用完整路径")
				return
			}
			p.warn("重新打开终端后核实 evospec --version，现有会话请使用 " + target)
		}
	}
	if !bytes.Equal(record.Bytes(), r.encode()) {
		s.writes = append(s.writes, platform.Put(record, r.encode(), 0600))
	}
	if len(s.writes) == 0 {
		return
	}
	verifyPath := s.verify
	s.verify = func() error {
		if err := verifyStart(target, digest); err != nil {
			return err
		}
		saved, err := platform.Capture(recordPath, false)
		if err != nil || !bytes.Equal(saved.Bytes(), r.encode()) {
			return platform.ErrChanged
		}
		if verifyPath != nil {
			return verifyPath()
		}
		return nil
	}
}

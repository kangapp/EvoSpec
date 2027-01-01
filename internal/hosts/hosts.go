// Package hosts describes native discovery locations. It never starts a host,
// executes project configuration or infers a session's state from file presence.
package hosts

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"evospec/internal/platform"
)

const (
	Codex   = "codex"
	Claude  = "claude-code"
	Cursor  = "cursor"
	Agents  = "agents"
	User    = "user"
	Project = "project"
)

// Agents is an explicit directory convention, never another native consumer.
var All = []string{Codex, Claude, Cursor}
var Known = []string{Codex, Claude, Cursor, Agents}

var specs = map[string]struct {
	dir   string
	guide func(Env) Entry
}{
	Codex:  {".agents", Env.CodexEntry},
	Claude: {".claude", Env.ClaudeEntry},
	Cursor: {".cursor", Env.CursorEntry},
	Agents: {".agents", Env.AgentsEntry},
}

type Env struct {
	Home, CWD, Project, CodexHome, ClaudeHome string
	Hints                                     []string
}

func Detect(project string) (Env, error) {
	var e Env
	h, err := os.UserHomeDir()
	if err != nil {
		return e, err
	}
	e.Home, err = platform.CanonicalDir(h)
	if err != nil {
		return e, err
	}
	e.CWD, err = platform.CanonicalDir(".")
	if err != nil {
		return e, err
	}
	e.CodexHome = configDir(h, e.Home, ".codex", "CODEX_HOME")
	e.ClaudeHome = configDir(h, e.Home, ".claude", "CLAUDE_CONFIG_DIR")
	if project != "" {
		e.Project, err = platform.CanonicalDir(project)
		if err != nil {
			return e, err
		}
	} else {
		for p := e.CWD; p != e.Home && filepath.Dir(p) != p; p = filepath.Dir(p) {
			if Exists(filepath.Join(p, ".git")) {
				e.Project = p
				break
			}
		}
		if e.Project == "" && e.Home != e.CWD && e.CWD != filepath.Dir(e.CWD) {
			// A non-Git root can only be inferred for an already managed entry
			// in the current directory, never from arbitrary ancestor markers.
			for _, f := range []string{"AGENTS.md", "AGENTS.override.md", ".claude/rules/evospec.md", ".cursor/rules/evospec.mdc"} {
				if ManagedText(filepath.Join(e.CWD, f)) {
					e.Project = e.CWD
					break
				}
			}
		}
	}
	if e.Project != "" && (e.Project == filepath.Dir(e.Project) || e.Project == e.Home) {
		return e, fmt.Errorf("请指定独立的项目目录，不能以主目录或磁盘根目录作为项目")
	}
	if os.Getenv("CODEX_THREAD_ID") != "" {
		e.Hints = append(e.Hints, Codex)
	}
	if os.Getenv("CLAUDECODE") == "1" {
		e.Hints = append(e.Hints, Claude)
	}
	if os.Getenv("CURSOR_TRACE_ID") != "" {
		e.Hints = append(e.Hints, Cursor)
	}
	return e, nil
}
func configDir(rawHome, home, def, key string) string {
	p := os.Getenv(key)
	if p == "" || !filepath.IsAbs(p) {
		return filepath.Join(home, def)
	}
	// HOME itself can have a system alias, e.g. /var on macOS. Resolve
	// that prefix even when the configuration directory is not created
	// yet. Descendant links still go through the ordinary safety checks.
	if platform.Within(rawHome, p) {
		rel, _ := filepath.Rel(rawHome, p)
		return filepath.Join(home, rel)
	}
	return filepath.Clean(p)
}

func Exists(p string) bool {
	_, err := os.Lstat(p)
	return !os.IsNotExist(err)
}

func (e Env) Base(scope string) string {
	if scope == Project {
		return e.Project
	}
	return e.Home
}

func (e Env) Skills(host, scope string) string {
	d := specs[host].dir
	if scope == User && host == Claude {
		return filepath.Join(e.ClaudeHome, "skills")
	}
	return filepath.Join(e.Base(scope), d, "skills")
}

// Candidates contains known locations only, not evidence of the selected Skill.
func (e Env) Candidates(host, scope string) []string {
	if e.Base(scope) == "" {
		return nil
	}
	paths := []string{e.Skills(host, scope)}
	if host == Codex {
		if scope == User {
			paths = append(paths, filepath.Join(e.CodexHome, "skills"))
		}
		if scope == Project && platform.Within(e.Project, e.CWD) {
			for d := e.CWD; d != e.Project && filepath.Dir(d) != d; d = filepath.Dir(d) {
				paths = append(paths, filepath.Join(d, ".agents", "skills"))
			}
		}
	}
	if host == Cursor {
		// CLAUDE_CONFIG_DIR changes Claude Code's view, not Cursor's.
		paths = append(paths, e.Skills(Codex, scope), filepath.Join(e.Base(scope), ".claude", "skills"))
	}
	return paths
}

// Consumers describe native discovery, not a registry of installed hosts.
func (e Env) SkillUsers(dir, scope string) []string {
	var list []string
	for _, h := range All {
		// A temporary profile does not make Claude Code's default directory
		// exclusive to Cursor.
		if slices.Contains(e.Candidates(h, scope), dir) || h == Claude && dir == filepath.Join(e.Base(scope), ".claude", "skills") {
			list = append(list, h)
		}
	}
	return list
}

func ManagedText(p string) bool {
	s, err := platform.Capture(p, false)
	if err != nil {
		return false
	}
	lower := strings.ToLower(string(s.Bytes()))
	return strings.Contains(lower, "evospec:begin") || strings.Contains(lower, "evospec:end") || strings.Contains(lower, "本项目已启用 evospec")
}

// A unique shell signal can identify the host. Installed binaries alone do not
// identify who initiated a management operation.
func (e Env) Suggested() []string {
	if len(e.Hints) > 0 {
		return e.Hints
	}
	var found []string
	for _, host := range All {
		if Exists(e.Skills(host, User)) || e.Project != "" && Exists(e.Skills(host, Project)) {
			found = append(found, host)
		}
	}
	return found
}

func CSV(hosts []string) string { return strings.Join(hosts, "、") }

func Validate(hosts []string) error {
	for _, h := range hosts {
		if !slices.Contains(Known, h) {
			return fmt.Errorf("未知宿主 %q，可选 %s", h, CSV(Known))
		}
	}
	return nil
}

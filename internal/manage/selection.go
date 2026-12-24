package manage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"evospec/internal/platform"
	"evospec/resources"
)

const selectionFile = ".evospec-selection.json"

// Selection describes one physical discovery location, independent of the
// hosts that can see it. Both lists follow the built-in catalogue order.
type Selection struct {
	Skills      []string `json:"skills"`
	AutoExplore []string `json:"auto_explore"`
}

func SkillNames(value string) ([]string, error) {
	var out []string
	for _, token := range strings.Split(value, ",") {
		switch token = strings.TrimSpace(token); token {
		case "core":
			out = append(out, resources.Core...)
		case "exploration":
			out = append(out, resources.Exploration...)
		case "all":
			out = append(out, resources.Names...)
		default:
			name := "evospec-" + strings.TrimPrefix(token, "evospec-")
			if !slices.Contains(resources.Names, name) {
				return nil, fmt.Errorf("未知 Skill %q，请用 all、core、exploration 或逗号分隔的名称", token)
			}
			out = append(out, name)
		}
	}
	return Unique(out), nil
}

func (s Selection) equal(other Selection) bool {
	return slices.Equal(s.Skills, other.Skills) && slices.Equal(s.AutoExplore, other.AutoExplore)
}

func (s Selection) describe() string {
	if len(s.Skills) == 0 {
		return "未安装 Skill"
	}
	label := strings.Join(s.Skills, "、")
	switch {
	case slices.Equal(s.Skills, resources.Names):
		label = "全部 13 项"
	case slices.Equal(s.Skills, resources.Core):
		label = "核心 5 项"
	case slices.Equal(s.Skills, resources.Exploration):
		label = "专业探索 8 项"
	}
	if len(s.AutoExplore) == 0 {
		return label + "，默认隔离"
	}
	return label + "，宿主能发现此目录时，未启用项目或无项目也可按意图使用 " + strings.Join(s.AutoExplore, "、")
}

// A receipt records intent, never file ownership. Never use it as a path
// source. Only accept canonical records over the known names and modes.
type receipt struct {
	Format int `json:"format"`
	Selection
	Checksum string `json:"checksum"`
}

func (s Selection) encode() []byte {
	payload, _ := json.Marshal(s)
	data, _ := json.MarshalIndent(receipt{1, s, resources.Hash(payload)}, "", "  ")
	return append(data, '\n')
}

func (set *skillSet) readSelection() error {
	snap, err := platform.Capture(filepath.Join(set.path, selectionFile), false)
	if err != nil {
		return err
	}
	set.record = snap
	set.selected.AutoExplore = []string{}
	if !snap.Exists() {
		// Legacy releases were installed as a complete group.
		if set.count > 0 {
			if set.version == resources.Version {
				return fmt.Errorf("缺少选择记录，无法确认原范围，请核实并恢复 %s", snap.Path)
			}
			set.selected.Skills = resources.Names
			if set.version == "0.1.0" {
				set.selected.Skills = resources.Core
			}
		}
		return nil
	}
	var rec receipt
	raw := resources.LF(snap.Bytes())
	if json.Unmarshal(raw, &rec) == nil {
		set.selected = Selection{Skills: []string{}, AutoExplore: []string{}}
		for _, name := range resources.Names {
			if !slices.Contains(rec.Skills, name) {
				continue
			}
			set.selected.Skills = append(set.selected.Skills, name)
			if slices.Contains(resources.Exploration, name) && slices.Contains(rec.AutoExplore, name) {
				set.selected.AutoExplore = append(set.selected.AutoExplore, name)
			}
		}
		if len(set.selected.Skills) > 0 && bytes.Equal(raw, set.selected.encode()) {
			return nil
		}
	}
	return fmt.Errorf("选择记录格式、范围或内容已变化，请核实 %s", snap.Path)
}

// targetSelection is additive on install, subtractive on uninstall. A version
// update never expands a user's selection. Only explicit opt-in changes scope.
func (p *Plan) targetSelection(old Selection, op string) Selection {
	chosen := old.Skills
	if p.o.Skills != "" {
		chosen, _ = SkillNames(p.o.Skills) // validated before planning
	} else if op == "install" && len(chosen) == 0 {
		chosen = resources.Names
	}
	next := Selection{Skills: []string{}, AutoExplore: []string{}}
	for _, name := range resources.Names {
		exists, selected := slices.Contains(old.Skills, name), slices.Contains(chosen, name)
		keep := exists
		if selected && op != "update" {
			keep = op == "install"
		}
		if !keep {
			continue
		}
		next.Skills = append(next.Skills, name)
		auto := slices.Contains(old.AutoExplore, name)
		if selected && p.o.AutoExplore != "" {
			auto = p.o.AutoExplore == "on" && slices.Contains(resources.Exploration, name)
		}
		if auto {
			next.AutoExplore = append(next.AutoExplore, name)
		}
	}
	return next
}

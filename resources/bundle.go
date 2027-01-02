// Package resources assembles self-contained, host-independent skill directories.
package resources

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"
)

//go:embed VERSION
var release string

//go:embed guidance/project.md
var rawGuide []byte

//go:embed guidance/index.md
var rawIndex []byte

var Index = LF(rawIndex)
var Guide = LF(rawGuide)

//go:embed skills references
//go:embed tools/evospec-impact/SKILL.md tools/evospec-impact/agents/openai.yaml tools/evospec-impact/references/*.md tools/evospec-impact/scripts/*.py
//go:embed tools/evospec-challenge/SKILL.md tools/evospec-challenge/agents/openai.yaml tools/evospec-challenge/references/*.md tools/evospec-challenge/scripts/*.py
//go:embed tools/evospec-sharpen/SKILL.md tools/evospec-sharpen/agents/openai.yaml
//go:embed tools/evospec-design-check/SKILL.md tools/evospec-design-check/agents/openai.yaml tools/evospec-design-check/scripts/design-lint.mjs
//go:embed tools/evospec-review/SKILL.md tools/evospec-review/agents/openai.yaml
var content embed.FS

var Version = strings.TrimSpace(release)

var names012 = []string{
	"evospec-explore", "evospec-evolve", "evospec-change", "evospec-acceptance", "evospec-audit",
}

var Names = append(names012, "evospec-design")

const ManifestFile = "evospec.json"

type Manifest struct {
	Format  int               `json:"format"`
	Name    string            `json:"name"`
	Version string            `json:"version"`
	Files   map[string]string `json:"files"`
}

func Hash(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func LF(b []byte) []byte {
	return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
}

func ValidVersion(v string) bool {
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return false
	}
	for _, s := range parts {
		i, err := strconv.ParseUint(s, 10, 32)
		if err != nil || strconv.FormatUint(i, 10) != s {
			return false
		}
	}
	return true
}

// Compare returns the ordering of two valid, three-component release numbers.
func Compare(a, b string) int {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i, s := range x {
		n, _ := strconv.ParseUint(s, 10, 32)
		m, _ := strconv.ParseUint(y[i], 10, 32)
		if n < m {
			return -1
		}
		if n > m {
			return 1
		}
	}
	return 0
}

func assemble(dir string, files map[string][]byte, dest string) error {
	return fs.WalkDir(content, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel := path.Join(dest, strings.TrimPrefix(p, dir+"/"))
		if _, ok := files[rel]; ok {
			return fmt.Errorf("资源路径重复 %s", rel)
		}
		b, err := content.ReadFile(p)
		if err != nil {
			return err
		}
		files[rel] = b
		return nil
	})
}

// Build only copies bytes. References in source use their final installed paths.
func Build() (map[string]map[string][]byte, error) {
	if baselineError != nil {
		return nil, baselineError
	}
	if !ValidVersion(Version) || !strings.HasPrefix(string(Guide), "## 本项目已启用 EvoSpec "+Version+"\n") {
		return nil, fmt.Errorf("项目引导与程序版本不一致")
	}
	result := make(map[string]map[string][]byte)
	for _, name := range Names {
		files := map[string][]byte{}
		if err := assemble("skills/"+name, files, ""); err != nil {
			return nil, err
		}
		if err := assemble("references", files, "references/shared"); err != nil {
			return nil, err
		}
		m := Manifest{Format: 1, Name: name, Version: Version, Files: map[string]string{}}
		for rel, b := range files {
			m.Files[rel] = Hash(LF(b))
		}
		b, err := json.MarshalIndent(m, "", "  ")
		if err != nil {
			return nil, err
		}
		files[ManifestFile] = append(b, '\n')
		if _, err := Inspect(name, files); err != nil {
			return nil, err
		}
		result[name] = files
	}
	return result, nil
}

// Inspect checks a complete directory read from disk. The manifest is never
// used to construct filesystem operations or to follow paths supplied by a user.
func Inspect(name string, files map[string][]byte) (Manifest, error) {
	var m Manifest
	raw := LF(files[ManifestFile])
	if err := json.Unmarshal(raw, &m); err != nil {
		return m, fmt.Errorf("%s 的管理清单缺失或不可读", name)
	}
	if m.Format != 1 || m.Name != name || !ValidVersion(m.Version) {
		return m, fmt.Errorf("%s 的管理格式、归属或版本未知", name)
	}
	canonical, _ := json.MarshalIndent(m, "", "  ")
	if !bytes.Equal(raw, append(canonical, '\n')) || len(files) != len(m.Files)+1 {
		return m, fmt.Errorf("%s 的清单、文件集合有变化", name)
	}
	for rel, b := range files {
		if rel == ManifestFile {
			continue
		}
		if !fs.ValidPath(rel) || strings.ContainsAny(rel, ":\\") ||
			(rel != "SKILL.md" && !strings.HasPrefix(rel, "references/")) ||
			path.Ext(rel) != ".md" || m.Files[rel] != Hash(LF(b)) {
			return m, fmt.Errorf("%s 中存在未受管或已修改的文件 %s", name, rel)
		}
	}
	body := string(LF(files["SKILL.md"]))
	if !strings.HasPrefix(body, "---\nname: "+name+"\ndescription: ") ||
		!strings.Contains(body, " · EvoSpec "+m.Version+"\n") {
		return m, fmt.Errorf("%s 入口与清单不匹配", name)
	}
	return m, nil
}

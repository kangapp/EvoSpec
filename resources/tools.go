package resources

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
)

var ToolNames = []string{"impact", "challenge", "sharpen", "design-check", "review"}

var toolLabels = map[string]string{
	"impact":       "影响分析",
	"challenge":    "检验判断",
	"sharpen":      "想法翻译",
	"design-check": "界面体检",
	"review":       "变更复核",
}

var toolIntroducedIn = map[string]string{
	"impact":       "0.4.0",
	"challenge":    "0.4.0",
	"sharpen":      "0.5.2",
	"design-check": "0.5.4",
	"review":       "0.5.4",
}

func ToolLabel(key string) string {
	if label, ok := toolLabels[key]; ok {
		return label
	}
	return key
}

// NewToolsSinceTool returns bundled tools absent from an older released tool pack.
func NewToolsSinceTool(oldToolVersion string) []string {
	prev, ok := catalog.Releases[oldToolVersion]
	if !ok || !ValidVersion(oldToolVersion) || Compare(oldToolVersion, ToolVersion()) >= 0 {
		return nil
	}
	var added []string
	for _, key := range ToolNames {
		if _, existed := prev["evospec-"+key]; !existed {
			added = append(added, key)
		}
	}
	return added
}

// NewToolsSinceRelease returns bundled tools introduced after an older EvoSpec release.
func NewToolsSinceRelease(oldVersion string) []string {
	if !ValidVersion(oldVersion) || Compare(oldVersion, Version) >= 0 {
		return nil
	}
	var added []string
	for _, key := range ToolNames {
		since := toolIntroducedIn[key]
		if since != "" && Compare(oldVersion, since) < 0 && Compare(Version, since) >= 0 {
			added = append(added, key)
		}
	}
	return added
}

//go:embed tool-releases.json
var toolReleases []byte

var catalog struct {
	Current  string                       `json:"current"`
	Releases map[string]map[string]string `json:"releases"`
}

func init() {
	if err := json.Unmarshal(toolReleases, &catalog); err != nil {
		panic(err)
	}
}

func ToolVersion() string { return catalog.Current }

// The release binds the payload. A separate pair binds this installation.
type toolManifest struct {
	Manifest
	ID string `json:"installation"`
}
type toolRecord struct {
	Format int    `json:"format"`
	Name   string `json:"name"`
	Scope  string `json:"scope"`
	ID     string `json:"installation"`
	Digest string `json:"manifest"`
}

func toolJSON(v any) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return append(b, '\n')
}

func record(m toolManifest, scope string) []byte {
	return toolJSON(toolRecord{1, m.Name, scope, m.ID, Hash(toolJSON(m))})
}

func released(m Manifest) bool {
	data, _ := json.Marshal(m)
	return ValidVersion(m.Version) && catalog.Releases[m.Version][m.Name] == Hash(data)
}

func BuildTool(key, scope, id string) (map[string][]byte, []byte, error) {
	if !slices.Contains(ToolNames, key) {
		return nil, nil, fmt.Errorf("未知工具 %q", key)
	}
	name := "evospec-" + key
	files := map[string][]byte{}
	if err := assemble("tools/"+name, files, ""); err != nil {
		return nil, nil, err
	}
	if id == "" {
		var b [16]byte
		rand.Read(b[:])
		id = hex.EncodeToString(b[:])
	}
	m := toolManifest{Manifest{1, name, ToolVersion(), map[string]string{}}, id}
	for rel, b := range files {
		m.Files[rel] = Hash(LF(b))
	}
	if !released(m.Manifest) {
		return nil, nil, fmt.Errorf("%s 随附内容与工具包 %s 发行依据不符", name, m.Version)
	}
	files[ManifestFile] = toolJSON(m)
	return files, record(m, scope), nil
}

// InspectTool never uses on-disk paths to access the filesystem.
func InspectTool(key, scope string, files map[string][]byte, receipt []byte) (version, id string, err error) {
	var m toolManifest
	raw := LF(files[ManifestFile])
	if json.Unmarshal(raw, &m) != nil || m.Format != 1 || m.Name != "evospec-"+key || !ValidVersion(m.Version) || len(m.ID) != 32 || !bytes.Equal(raw, toolJSON(m)) || !bytes.Equal(LF(receipt), record(m, scope)) {
		return "", "", fmt.Errorf("工具清单与目录外管理记录缺失或不匹配")
	}
	if _, err := hex.DecodeString(m.ID); err != nil {
		return "", "", fmt.Errorf("工具安装标识无效")
	}
	if !released(m.Manifest) {
		return m.Version, "", fmt.Errorf("本程序无法核实工具包 %s 的发行依据", m.Version)
	}
	for path, hash := range m.Files {
		b, ok := files[path]
		if !ok || Hash(LF(b)) != hash {
			return m.Version, "", fmt.Errorf("工具文件缺失或有修改 %s", path)
		}
	}
	if len(files) != len(m.Files)+1 {
		return m.Version, "", fmt.Errorf("工具目录含额外文件")
	}
	return m.Version, m.ID, nil
}

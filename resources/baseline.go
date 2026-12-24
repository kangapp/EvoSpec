package resources

import (
	"bytes"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// Baseline is produced from the release payload, never from installed files.
// Compatible is set only when the next release has verified mixed use.
type Baseline struct {
	Version    string            `json:"version"`
	Skills     map[string]string `json:"skills"`
	Natural    map[string]string `json:"natural,omitempty"`
	Guide      string            `json:"guide"`
	Blocks     map[string]string `json:"blocks"`
	Compatible bool              `json:"compatible"`
}

//go:embed predecessor.json
var predecessor []byte

var Previous, baselineError = readBaseline(predecessor)

func BlockHash(version, origin string, sep int, body []byte) string {
	return Hash(append([]byte(fmt.Sprintf("1|%s|%s|%d\n", version, origin, sep)), LF(body)...))
}

func CurrentBaseline() (Baseline, error) {
	kit, err := Build()
	if err != nil {
		return Baseline{}, err
	}
	b := Baseline{Version: Version, Skills: map[string]string{}, Guide: Hash(Guide), Blocks: map[string]string{}}
	for name, files := range kit {
		b.Skills[name] = Hash(LF(files[ManifestFile]))
	}
	expanded, err := Natural()
	if err != nil {
		return Baseline{}, err
	}
	b.Natural = map[string]string{}
	for name, files := range expanded {
		b.Natural[name] = Hash(LF(files[ManifestFile]))
	}
	for _, origin := range []string{"existing", "created"} {
		for sep := 0; sep <= 2 && (origin == "existing" || sep == 0); sep++ {
			b.Blocks[fmt.Sprint(origin, sep)] = BlockHash(Version, origin, sep, Guide)
		}
	}
	return b, nil
}

func readBaseline(raw []byte) (*Baseline, error) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil
	}
	var b Baseline
	valid := func(s string) bool {
		_, err := hex.DecodeString(s)
		return len(s) == 64 && err == nil
	}
	if err := json.Unmarshal(raw, &b); err != nil || !ValidVersion(Version) || !ValidVersion(b.Version) || Compare(b.Version, Version) >= 0 ||
		len(b.Blocks) != 4 || !valid(b.Guide) {
		return nil, fmt.Errorf("前序发行基线无效，请核实来源和版本")
	}
	names, modes := Names, Exploration
	if b.Version == "0.1.0" {
		names, modes = Core, nil
	}
	if len(b.Skills) != len(names) || len(b.Natural) != len(modes) {
		return nil, fmt.Errorf("前序 Skill 范围不匹配")
	}
	for _, name := range modes {
		if !valid(b.Natural[name]) || b.Natural[name] == b.Skills[name] {
			return nil, fmt.Errorf("前序自然使用摘要无效 %s", name)
		}
	}
	for _, name := range names {
		if !valid(b.Skills[name]) {
			return nil, fmt.Errorf("前序 Skill 摘要无效 %s", name)
		}
	}
	for _, key := range []string{"created0", "existing0", "existing1", "existing2"} {
		if !valid(b.Blocks[key]) {
			return nil, fmt.Errorf("前序引导摘要无效 %s", key)
		}
	}
	return &b, nil
}

package resources

import (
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
	Guide      string            `json:"guide"`
	Blocks     map[string]string `json:"blocks"`
	Compatible bool              `json:"compatible"`
}

//go:embed baselines.json
var history []byte

// Baselines holds the release history in ascending order.
var Baselines, baselineError = readBaselines(history)

func baselinePath(version string) []Baseline {
	for i := range Baselines {
		if Baselines[i].Version == version {
			return Baselines[i:]
		}
	}
	return nil
}

func BaselineFor(version string) *Baseline {
	if path := baselinePath(version); len(path) > 0 {
		return &path[0]
	}
	return nil
}

// RequiresPairedUpdate checks every release boundary from a known version.
func RequiresPairedUpdate(version string) bool {
	for _, b := range baselinePath(version) {
		if !b.Compatible {
			return true
		}
	}
	return false
}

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
	for _, origin := range []string{"existing", "created"} {
		for sep := 0; sep <= 2 && (origin == "existing" || sep == 0); sep++ {
			b.Blocks[fmt.Sprint(origin, sep)] = BlockHash(Version, origin, sep, Guide)
		}
	}
	return b, nil
}

func readBaselines(raw []byte) ([]Baseline, error) {
	var list []Baseline
	if err := json.Unmarshal(raw, &list); err != nil || len(list) == 0 || !ValidVersion(Version) {
		return nil, fmt.Errorf("前序发行基线无效，请核实来源和版本")
	}
	for i, b := range list {
		if !ValidVersion(b.Version) || Compare(b.Version, Version) >= 0 || i > 0 && Compare(list[i-1].Version, b.Version) >= 0 {
			return nil, fmt.Errorf("前序发行版本无效或顺序错误 %s", b.Version)
		}
		if err := b.validate(); err != nil {
			return nil, fmt.Errorf("%s: %w", b.Version, err)
		}
	}
	return list, nil
}

func (b Baseline) validate() error {
	valid := func(s string) bool {
		_, err := hex.DecodeString(s)
		return len(s) == 64 && err == nil
	}
	if len(b.Blocks) != 4 || !valid(b.Guide) {
		return fmt.Errorf("前序引导基线无效")
	}
	// Validate the exact release inventory, including across the five-to-six upgrade.
	names := Names
	if b.Version == "0.1.2" {
		names = names012
	}
	if len(b.Skills) != len(names) {
		return fmt.Errorf("前序发行的 Skill 集合不匹配")
	}
	for _, name := range names {
		if !valid(b.Skills[name]) {
			return fmt.Errorf("前序 Skill 摘要无效 %s", name)
		}
	}
	for _, key := range []string{"created0", "existing0", "existing1", "existing2"} {
		if !valid(b.Blocks[key]) {
			return fmt.Errorf("前序引导摘要无效 %s", key)
		}
	}
	return nil
}

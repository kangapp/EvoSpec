package resources

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestToolRelease(t *testing.T) {
	cases := []struct {
		key        string
		wantFiles  int
		hasScripts bool
		editTarget string
	}{
		{"impact", 6, true, "scripts/check.py"},
		{"challenge", 7, true, "scripts/check.py"},
		{"sharpen", 2, false, "SKILL.md"},
	}
	for _, tc := range cases {
		files, receipt, err := BuildTool(tc.key, "project", "")
		if err != nil || len(files) != tc.wantFiles+1 || len(files["SKILL.md"]) == 0 || len(files["agents/openai.yaml"]) == 0 {
			t.Fatal(tc.key, len(files), err)
		}
		if tc.hasScripts && len(files["scripts/check.py"]) == 0 {
			t.Fatal(tc.key, "missing scripts/check.py")
		}
		if !tc.hasScripts && len(files["scripts/check.py"]) != 0 {
			t.Fatal(tc.key, "unexpected scripts/check.py")
		}
		for path, b := range files {
			files[path] = bytes.ReplaceAll(LF(b), []byte("\n"), []byte("\r\n"))
		}
		v, id, err := InspectTool(tc.key, "project", files, receipt)
		if err != nil || v != ToolVersion() || id == "" {
			t.Fatal(tc.key, v, err)
		}
		_, other, _ := BuildTool(tc.key, "project", "")
		if _, _, err := InspectTool(tc.key, "project", files, other); err == nil {
			t.Fatal("unpaired record")
		}
		if _, _, err := InspectTool(tc.key, "user", files, receipt); err == nil {
			t.Fatal("wrong scope")
		}
		files[tc.editTarget] = []byte("edited")
		if _, _, err := InspectTool(tc.key, "project", files, receipt); err == nil {
			t.Fatal("manual edit")
		}
		var m toolManifest
		if err := json.Unmarshal(files[ManifestFile], &m); err != nil {
			t.Fatal(err)
		}
		m.Files[tc.editTarget] = Hash(files[tc.editTarget])
		files[ManifestFile] = toolJSON(m)
		if _, _, err := InspectTool(tc.key, "project", files, record(m, "project")); err == nil {
			t.Fatal("locally rebuilt manifest")
		}
	}
}

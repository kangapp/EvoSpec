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
		wantScript string
		editTarget string
	}{
		{"impact", 6, "scripts/check.py", "scripts/check.py"},
		{"challenge", 7, "scripts/check.py", "scripts/check.py"},
		{"sharpen", 2, "", "SKILL.md"},
		{"design-check", 3, "scripts/design-lint.mjs", "scripts/design-lint.mjs"},
		{"review", 2, "", "SKILL.md"},
	}
	for _, tc := range cases {
		files, receipt, err := BuildTool(tc.key, "project", "")
		if err != nil || len(files) != tc.wantFiles+1 || len(files["SKILL.md"]) == 0 || len(files["agents/openai.yaml"]) == 0 {
			t.Fatal(tc.key, len(files), err)
		}
		if tc.wantScript != "" && len(files[tc.wantScript]) == 0 {
			t.Fatal(tc.key, "missing", tc.wantScript)
		}
		if tc.wantScript == "" && (len(files["scripts/check.py"]) != 0 || len(files["scripts/design-lint.mjs"]) != 0) {
			t.Fatal(tc.key, "unexpected script")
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

func TestNewToolsSince(t *testing.T) {
	if got := NewToolsSinceTool("1.0.3"); len(got) != 3 || got[0] != "sharpen" || got[1] != "design-check" || got[2] != "review" {
		t.Fatalf("NewToolsSinceTool(1.0.3) = %v, want [sharpen design-check review]", got)
	}
	if got := NewToolsSinceTool("1.1.0"); len(got) != 2 || got[0] != "design-check" || got[1] != "review" {
		t.Fatalf("NewToolsSinceTool(1.1.0) = %v, want [design-check review]", got)
	}
	if got := NewToolsSinceTool("1.2.0"); len(got) != 1 || got[0] != "review" {
		t.Fatalf("NewToolsSinceTool(1.2.0) = %v, want [review]", got)
	}
	if got := NewToolsSinceTool(ToolVersion()); len(got) != 0 {
		t.Fatalf("NewToolsSinceTool(current) = %v, want empty", got)
	}
	if got := NewToolsSinceRelease("0.3.0"); len(got) != 5 || got[0] != "impact" || got[1] != "challenge" || got[2] != "sharpen" || got[3] != "design-check" || got[4] != "review" {
		t.Fatalf("NewToolsSinceRelease(0.3.0) = %v, want all 5 tools", got)
	}
	if got := NewToolsSinceRelease("0.5.1"); len(got) != 3 || got[0] != "sharpen" || got[1] != "design-check" || got[2] != "review" {
		t.Fatalf("NewToolsSinceRelease(0.5.1) = %v, want [sharpen design-check review]", got)
	}
	if got := NewToolsSinceRelease("0.5.3"); len(got) != 2 || got[0] != "design-check" || got[1] != "review" {
		t.Fatalf("NewToolsSinceRelease(0.5.3) = %v, want [design-check review]", got)
	}
	if got := NewToolsSinceRelease(Version); len(got) != 0 {
		t.Fatalf("NewToolsSinceRelease(current) = %v, want empty", got)
	}
}

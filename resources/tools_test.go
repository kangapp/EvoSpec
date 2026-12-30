package resources

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestToolRelease(t *testing.T) {
	for key, want := range map[string]int{"impact": 6, "challenge": 7} {
		files, receipt, err := BuildTool(key, "project", "")
		if err != nil || len(files) != want+1 || len(files["agents/openai.yaml"]) == 0 || len(files["scripts/check.py"]) == 0 {
			t.Fatal(key, err)
		}
		for path, b := range files {
			files[path] = bytes.ReplaceAll(LF(b), []byte("\n"), []byte("\r\n"))
		}
		v, id, err := InspectTool(key, "project", files, receipt)
		if err != nil || v != ToolVersion() || id == "" {
			t.Fatal(key, v, err)
		}
		_, other, _ := BuildTool(key, "project", "")
		if _, _, err := InspectTool(key, "project", files, other); err == nil {
			t.Fatal("unpaired record")
		}
		if _, _, err := InspectTool(key, "user", files, receipt); err == nil {
			t.Fatal("wrong scope")
		}
		files["scripts/check.py"] = []byte("edited")
		if _, _, err := InspectTool(key, "project", files, receipt); err == nil {
			t.Fatal("manual edit")
		}
		var m toolManifest
		if err := json.Unmarshal(files[ManifestFile], &m); err != nil {
			t.Fatal(err)
		}
		m.Files["scripts/check.py"] = Hash(files["scripts/check.py"])
		files[ManifestFile] = toolJSON(m)
		if _, _, err := InspectTool(key, "project", files, record(m, "project")); err == nil {
			t.Fatal("locally rebuilt manifest")
		}
	}
}

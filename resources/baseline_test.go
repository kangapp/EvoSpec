package resources

import (
	"encoding/json"
	"testing"
)

func TestBaseline(t *testing.T) {
	b, err := CurrentBaseline()
	if err != nil {
		t.Fatal(err)
	}
	data, _ := json.Marshal(b)
	if _, err := readBaseline(data); err == nil {
		t.Fatal("accepted same version")
	}
	b.Version = "0.0.1"
	data, _ = json.Marshal(b)
	if _, err := readBaseline(data); err != nil {
		t.Fatal(err)
	}
	name := Exploration[0]
	trusted := b.Natural[name]
	for _, bad := range []string{b.Skills[name], "invalid", ""} {
		b.Natural[name] = bad
		data, _ = json.Marshal(b)
		if _, err := readBaseline(data); err == nil {
			t.Fatal("accepted an invalid natural usage variant")
		}
	}
	b.Natural[name] = trusted
	delete(b.Blocks, "existing2")
	data, _ = json.Marshal(b)
	if _, err := readBaseline(data); err == nil {
		t.Fatal("accepted missing origin")
	}
}

func TestFirstReleaseBaseline(t *testing.T) {
	b, err := readBaseline(predecessor)
	if err != nil || b == nil || b.Version != "0.1.0" || len(b.Skills) != 5 || len(b.Natural) != 0 {
		t.Fatalf("expected five original skills: %v", err)
	}
	// Mixed-use compatibility was verified later. All original content
	// hashes must match the published, unmodified release manifest.
	b.Compatible = false
	raw, err := json.MarshalIndent(b, "", "  ")
	if err != nil || Hash(append(raw, '\n')) != "8d029c9501b646624c3f9346e68ddf17980fffeaf48acc025588e5672dc3be9f" {
		t.Fatalf("unexpected baseline for 0.1.0: %v", err)
	}
}

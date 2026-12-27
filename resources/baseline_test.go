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
	delete(b.Blocks, "existing2")
	data, _ = json.Marshal(b)
	if _, err := readBaseline(data); err == nil {
		t.Fatal("accepted missing origin")
	}
}

func TestFiveSkillPredecessor(t *testing.T) {
	b, err := CurrentBaseline()
	if err != nil {
		t.Fatal(err)
	}
	b.Version = "0.1.2"
	check := func(wantValid bool) {
		t.Helper()
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readBaseline(raw); (err == nil) != wantValid {
			t.Fatalf("valid = %t, %v", wantValid, err)
		}
	}
	check(false) // Design did not exist in this release.
	delete(b.Skills, "evospec-design")
	check(true)
	delete(b.Skills, "evospec-audit")
	check(false)
	b.Skills["evospec-design"] = b.Skills["evospec-explore"]
	check(false) // Five directories alone cannot establish the release.
}

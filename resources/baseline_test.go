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
	data, _ := json.Marshal([]Baseline{b})
	if _, err := readBaselines(data); err == nil {
		t.Fatal("accepted same version")
	}
	b.Version = "0.0.1"
	data, _ = json.Marshal([]Baseline{b})
	if _, err := readBaselines(data); err != nil {
		t.Fatal(err)
	}
	delete(b.Blocks, "existing2")
	data, _ = json.Marshal([]Baseline{b})
	if _, err := readBaselines(data); err == nil {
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
		raw, err := json.Marshal([]Baseline{b})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := readBaselines(raw); (err == nil) != wantValid {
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

func TestReleaseHistory(t *testing.T) {
	versions := []string{"0.1.2", "0.2.0", "0.3.0", "0.4.0", "0.4.1", "0.4.2", "0.5.0", "0.5.1", "0.5.2", "0.5.3"}
	if len(Baselines) != len(versions) || baselineError != nil {
		t.Fatal(len(Baselines), baselineError)
	}
	for i, version := range versions {
		if Baselines[i].Version != version || Baselines[i].Compatible || !RequiresPairedUpdate(version) {
			t.Fatal(version)
		}
	}
	for _, version := range []string{"", "0.1.1", "0.0.9", Version} {
		if BaselineFor(version) != nil || RequiresPairedUpdate(version) {
			t.Fatal(version)
		}
	}
}

func TestInvalidReleaseHistory(t *testing.T) {
	first, next := *BaselineFor("0.1.2"), *BaselineFor("0.2.0")
	for _, list := range [][]Baseline{nil, {}, {next, first}, {first, first}} {
		raw, _ := json.Marshal(list)
		if _, err := readBaselines(raw); err == nil {
			t.Fatal("accepted invalid history", list)
		}
	}
	for _, mutate := range []func(*Baseline){
		func(b *Baseline) { b.Version = "0.02.0" },
		func(b *Baseline) { b.Version = "99.0.0" },
		func(b *Baseline) { b.Guide = "bad" },
		func(b *Baseline) { b.Blocks["created0"] = "bad" },
		func(b *Baseline) { b.Skills["evospec-change"] = "bad" },
		func(b *Baseline) { delete(b.Skills, "evospec-design") },
	} {
		b, err := CurrentBaseline()
		if err != nil {
			t.Fatal(err)
		}
		b.Version = next.Version
		mutate(&b)
		raw, _ := json.Marshal([]Baseline{first, b})
		if _, err := readBaselines(raw); err == nil {
			t.Fatal("accepted invalid entry", b)
		}
	}
}

func TestRequiresPairedUpdate(t *testing.T) {
	old := Baselines
	t.Cleanup(func() { Baselines = old })
	Baselines = []Baseline{
		{Version: "0.2.0", Compatible: true},
		{Version: "0.3.0", Compatible: false},
		{Version: "0.4.0", Compatible: true},
	}
	if !RequiresPairedUpdate("0.2.0") || !RequiresPairedUpdate("0.3.0") || RequiresPairedUpdate("0.4.0") {
		t.Fatal("must check all and only edges from the installed release")
	}
	Baselines[1].Compatible = true
	if RequiresPairedUpdate("0.2.0") {
		t.Fatal("entire path is compatible")
	}
}

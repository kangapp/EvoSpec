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

// Command baseline writes the release's resource identity for the next build.
package main

import (
	"encoding/json"
	"log"
	"os"

	"evospec/resources"
)

func main() {
	b, err := resources.CurrentBaseline()
	if err != nil {
		log.Fatal(err)
	}
	out := json.NewEncoder(os.Stdout)
	out.SetIndent("", "  ")
	if err := out.Encode(b); err != nil {
		log.Fatal(err)
	}
}

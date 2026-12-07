package main

import (
	"testing"

	"github.com/HuskerMinion/techo5/echod/pkg/addonapi"
)

// The skin is what a device takes: every file within the limits and the budget, and a pack the
// device's own check passes, words readable on the ground, the cards and every part of the water.
func TestTheSkinFits(t *testing.T) {
	files, err := packFiles()
	if err != nil {
		t.Fatal(err)
	}
	used := 0
	for name, b := range files {
		w, h, err := addonapi.SkinFileDimensions(name, b)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		used += addonapi.ImageCost(w, h, len(b))
		t.Logf("%s: %d by %d, %d bytes", name, w, h, len(b))
	}
	if used > addonapi.MaxSkinBudget {
		t.Errorf("the files take %d of %d bytes", used, addonapi.MaxSkinBudget)
	}
	warnings, err := addonapi.ValidSkinPack([]byte(pack), files)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) > 0 {
		t.Errorf("set aside: %q", warnings)
	}
}

package main

import (
	"os/exec"
	"testing"
)

// TestClichesUpToDate fails when BenBalter/Cliches.yml no longer matches what
// script/cliches generates from the pinned upstream releases, such as after
// Renovate bumps a pin or someone edits the generated file by hand.
func TestClichesUpToDate(t *testing.T) {
	if testing.Short() {
		t.Skip("downloads proselint and write-good")
	}
	if out, err := exec.Command("go", "run", "./cmd/cliches", "-check").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
}

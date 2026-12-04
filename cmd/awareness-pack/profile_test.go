package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestProfileCommands(t *testing.T) {
	root, err := filepath.Abs("../../packs")
	if err != nil {
		t.Fatal(err)
	}
	manifest := "../../profiles/starter/small-business.yaml"
	for _, command := range []string{"validate", "resolve", "inspect", "opml", "inventory", "provenance", "licensing", "lock"} {
		t.Run(command, func(t *testing.T) {
			var a, b bytes.Buffer
			if err := run([]string{"profile", command, "-dir", root, manifest}, &a); err != nil {
				t.Fatal(err)
			}
			// Use the same two directories in reverse order for the second run.
			dirs := []string{"profile", command, "-dir", filepath.Join(root, "starter"), "-dir", filepath.Join(root, "examples"), manifest}
			if err := run(dirs, &b); err != nil {
				t.Fatal(err)
			}
			if a.Len() == 0 || !bytes.Equal(a.Bytes(), b.Bytes()) {
				t.Fatalf("output differs when changing root locations")
			}
			switch command {
			case "validate":
				if !strings.Contains(a.String(), "Validated profile") {
					t.Fatal("validation did not report success")
				}
			case "opml":
				if !strings.Contains(a.String(), "<opml") {
					t.Fatal("invalid OPML")
				}
			case "lock":
				path := filepath.Join(t.TempDir(), "lock.json")
				if err := os.WriteFile(path, a.Bytes(), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := run([]string{"profile", "validate-lock", "-dir", root, manifest, path}, &b); err != nil {
					t.Fatal(err)
				}
			default:
				if !json.Valid(a.Bytes()) {
					t.Fatal("invalid JSON")
				}
			}
		})
	}
	var out bytes.Buffer
	err = run([]string{"profile", "opml", "-dir", root, "../../profiles/examples/construction.yaml"}, &out)
	if err == nil || out.Len() > 0 {
		t.Fatalf("illustrative profile exported OPML: %v", err)
	}
}

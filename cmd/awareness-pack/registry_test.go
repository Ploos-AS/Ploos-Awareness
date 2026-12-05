package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

func TestRegistryCommands(t *testing.T) {
	root, err := filepath.Abs("../../packs")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		command string
		args    []string
		want    []string
	}{
		{"list", []string{"-category", "geographic", "-country", "NO", "-language", "en"}, []string{`"id": "norway"`, `"id": "sirdal"`}},
		{"list", []string{"-scope", "municipality", "-scope-name", "Sirdal kommune", "-status", "illustrative"}, []string{`"id": "sirdal"`}},
		{"list", []string{"-verification", "verified", "-status", "usable"}, []string{`"id": "business"`, `"id": "church"`, `"id": "it"`, `"id": "norway"`}},
		{"inspect", []string{"-version", "0.1.0", "it"}, []string{`"status": "usable"`, `"method": "publisher-documentation"`, `"sha256":`}},
		{"versions", []string{"it"}, []string{`"0.1.0"`}},
		{"search", []string{"NÆRINGSLIV"}, []string{`"id": "business"`}},
		{"resolve", []string{"norway"}, []string{`"id": "norway"`}},
		{"validate", nil, []string{"Validated 10 pack(s), 14 version(s)."}},
		{"export", nil, []string{`"registry_version": "0.1"`, `"source_count": 64`}},
	}
	for i, tc := range cases {
		t.Run(fmt.Sprintf("%s-%d", tc.command, i), func(t *testing.T) {
			var out bytes.Buffer
			args := append([]string{"registry", tc.command, "-dir", root}, tc.args...)
			if err := run(args, &out); err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.want {
				if !strings.Contains(out.String(), want) {
					t.Fatalf("output missing %q: %s", want, out.String())
				}
			}
			if tc.command != "validate" && !json.Valid(out.Bytes()) {
				t.Fatal("invalid JSON output")
			}
		})
	}
	for _, args := range [][]string{
		{"registry"}, {"registry", "unknown"}, {"registry", "inspect"}, {"registry", "export", "extra"},
		{"registry", "search", "-dir", root, "  "},
		{"registry", "list", "-category", "unknown"},
		{"registry", "list", "-country", "NOR"},
		{"registry", "list", "-language", "Norsk"},
		{"registry", "list", "-verification", "unknown"},
		{"registry", "resolve", "-dir", root, "missing"},
		{"registry", "versions", "-dir", root, "missing"},
		{"registry", "inspect", "-dir", root, "-version", "900.0.0", "it"},
		{"registry", "list", "-dir", root, "-dir", root},
		{"registry", "export", "-dir", filepath.Join(root, "missing")},
	} {
		var out bytes.Buffer
		if err := run(args, &out); err == nil || out.Len() > 0 {
			t.Errorf("accepted invalid invocation %v: stdout=%q err=%v", args, out.String(), err)
		}
	}
}

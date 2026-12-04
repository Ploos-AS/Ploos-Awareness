package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	packDir := filepath.Join("..", "..", "packs", "starter")
	norway := filepath.Join(packDir, "norway.yaml")
	business := filepath.Join(packDir, "business.yaml")
	for _, command := range []string{"validate", "opml", "inventory"} {
		t.Run(command, func(t *testing.T) {
			var original, reordered bytes.Buffer
			if err := run([]string{command, norway, business}, &original); err != nil {
				t.Fatal(err)
			}
			if err := run([]string{command, business, norway}, &reordered); err != nil {
				t.Fatal(err)
			}
			if original.Len() == 0 || !bytes.Equal(original.Bytes(), reordered.Bytes()) {
				t.Fatal("outputs differ by argument order")
			}
		})
	}
	bad := filepath.Join("..", "..", "internal", "pack", "testdata", "unsafe-url.yaml")
	var out bytes.Buffer
	err := run([]string{"opml", norway, bad}, &out)
	if err == nil || !strings.Contains(err.Error(), "publisher.url") || out.Len() != 0 {
		t.Fatalf("invalid input: err=%v stdout=%q", err, out.String())
	}
}

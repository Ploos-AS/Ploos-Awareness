package adapter

import (
	"context"
	"testing"
	"time"
)

func TestFixtureDeterministicAndOffline(t *testing.T) {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	a := Fixture{Now: now}
	src := Source{ID: "p/s", StaleAfter: time.Hour}
	one, err := a.Fetch(context.Background(), src)
	if err != nil {
		t.Fatal(err)
	}
	two, err := a.Fetch(context.Background(), src)
	if err != nil {
		t.Fatal(err)
	}
	if one.Items[0].ID != two.Items[0].ID || one.Items[0].Origin != "fixture" || one.Items[0].PublishedAt.Known || one.Items[0].Severity.Known {
		t.Fatalf("not deterministic/explicit: %+v", one)
	}
	if a.Capabilities().NetworkRequired {
		t.Fatal("fixture must not use network")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.Fetch(ctx, src); err == nil {
		t.Fatal("ignored cancellation")
	}
}

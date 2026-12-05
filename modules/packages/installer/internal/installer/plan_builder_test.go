package installer

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"testing"
)

func TestPlanBuilderStopsAfterMissingKey(t *testing.T) {
	b := planBuilder{
		ctx: context.Background(),
		log: func(line string) { t.Fatalf("ran a later step: %s", line) },
	}
	missing := filepath.Join(t.TempDir(), "keys.txt")
	plan, err := b.readKey(missing).readLayout().prepareStorage()
	if plan != nil || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("got plan %v and error %v; want the missing key error", plan, err)
	}
}

func TestPrepareCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	catalog := Catalog{Profiles: []Profile{{Name: "test-host", Mode: Partitions}}}
	log := func(line string) { t.Fatalf("continued after cancellation: %s", line) }
	plan, err := catalog.Prepare(ctx, "test-host", "unused", log)
	if plan != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("got plan %v and error %v; want context.Canceled", plan, err)
	}
}

func TestPlanBuilderRejectsIncompletePlan(t *testing.T) {
	b := planBuilder{installProgram: "/bin/nixos-install"}
	if plan, err := b.prepareStorage(); plan != nil || err == nil {
		t.Fatal("prepared storage without a key or disk layout")
	}
}

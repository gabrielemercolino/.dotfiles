package installer

import (
	"context"
	"slices"
	"testing"
)

func TestInstallationTargets(t *testing.T) {
	cfg := hostConfig{
		Root: mountRoot,
		Key:  keyFile,
		Mounts: map[string]string{
			"/": "tmpfs", "/boot": "/dev/boot", "/nix": "/dev/root",
			"/home": "/dev/root", "/persistent": "/dev/root", "/swap": "/dev/root",
		},
	}
	cfg.Disks = map[string]diskConfig{"main": {Device: "/dev/mmcblk0", Destroy: true, Type: "gpt"}}
	targets, whole, err := installationTargets("chromebook", cfg)
	if err != nil || !whole || !slices.Equal(targets, []string{"/dev/mmcblk0"}) {
		t.Fatalf("unexpected Chromebook plan: %v, %v, %v", targets, whole, err)
	}
	if _, _, err := installationTargets("mini-pc", cfg); err == nil {
		t.Fatal("accepted a destructive whole-disk plan for Mini-PC")
	}

	boot := diskConfig{Device: "/dev/disk/by-label/NIXOS_BOOT", Type: "filesystem"}
	root := diskConfig{Device: "/dev/disk/by-label/NIXOS_ROOT", Type: "btrfs"}
	cfg.Disks = map[string]diskConfig{"boot": boot, "root": root}
	targets, whole, err = installationTargets("mini-pc", cfg)
	if err != nil || whole || !slices.Equal(targets, []string{boot.Device, root.Device}) {
		t.Fatalf("unexpected Mini-PC plan: %v, %v, %v", targets, whole, err)
	}
	root.Destroy = true
	cfg.Disks["root"] = root
	if _, _, err := installationTargets("mini-pc", cfg); err == nil {
		t.Fatal("accepted a destructive Mini-PC configuration")
	}
}

func TestRequireDiskConfirmation(t *testing.T) {
	p := &Plan{Confirmation: "WIPE /dev/mmcblk0"}
	log := func(string) { t.Fatal("started executing an unconfirmed plan") }
	if _, err := p.Mount(context.Background(), "y", log); err == nil {
		t.Fatal("accepted the wrong confirmation")
	}
	if err := p.Install(context.Background(), false, log); err == nil {
		t.Fatal("accepted an install before mounting")
	}
}

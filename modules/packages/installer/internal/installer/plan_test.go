package installer

import (
	"context"
	"slices"
	"strings"
	"testing"
)

func TestWholeDiskTargets(t *testing.T) {
	cfg := hostConfig{
		Root: mountRoot,
		Key:  keyFile,
		Mounts: map[string]string{
			"/": "tmpfs", "/persistent": "/dev/disk/by-partlabel/storage",
		},
		Disks: map[string]diskConfig{
			"storage": {Device: "/dev/disk/by-id/storage-drive", ContentDevice: "/dev/disk/by-id/storage-drive", Destroy: true, Type: "gpt"},
			"system":  {Device: "/dev/nvme0n1", ContentDevice: "/dev/nvme0n1", Destroy: true, Type: "gpt"},
		},
	}
	want := []diskTarget{{path: "/dev/disk/by-id/storage-drive"}, {path: "/dev/nvme0n1"}}
	if got, err := cfg.targets(WholeDisk); err != nil || !slices.Equal(got, want) {
		t.Fatalf("whole disks: got %v, %v; want %v", got, err, want)
	}
	if _, err := cfg.targets(Partitions); err == nil {
		t.Fatal("accepted GPT targets in partition mode")
	}
	d := cfg.Disks["system"]
	d.Destroy = false
	cfg.Disks["system"] = d
	if _, err := cfg.targets(WholeDisk); err == nil {
		t.Fatal("accepted a disk without wipe authorization")
	}
}

func TestPartitionTargets(t *testing.T) {
	const boot = "/dev/disk/by-label/MY_EFI"
	const data = "/dev/disk/by-label/MY_DATA"
	cfg := hostConfig{
		Root: mountRoot,
		Key:  keyFile,
		Mounts: map[string]string{
			"/": "tmpfs", "/boot": boot, "/persistent": data,
		},
		Disks: map[string]diskConfig{
			"efi":        {Device: boot, ContentDevice: boot, Type: "filesystem", Format: "vfat"},
			"linux-data": {Device: data, ContentDevice: data, Type: "btrfs", Format: "btrfs"},
		},
	}
	want := []diskTarget{{path: boot, label: "MY_EFI", format: "vfat"}, {path: data, label: "MY_DATA", format: "btrfs"}}
	if got, err := cfg.targets(Partitions); err != nil || !slices.Equal(got, want) {
		t.Fatalf("partitions: got %v, %v; want %v", got, err, want)
	}
	if _, err := cfg.targets(WholeDisk); err == nil {
		t.Fatal("accepted partition targets in whole-disk mode")
	}
	cfg.Mounts["/boot"] = "/dev/disk/by-label/WINDOWS"
	if _, err := cfg.targets(Partitions); err == nil {
		t.Fatal("accepted a mount outside the authorized partition list")
	}
	cfg.Mounts["/boot"] = boot
	d := cfg.Disks["efi"]
	d.ContentDevice = "/dev/disk/by-label/WINDOWS"
	cfg.Disks["efi"] = d
	if _, err := cfg.targets(Partitions); err == nil {
		t.Fatal("accepted a Disko content device outside the authorized partition list")
	}
	d.ContentDevice = boot
	d.Destroy = true
	cfg.Disks["efi"] = d
	if _, err := cfg.targets(Partitions); err == nil {
		t.Fatal("accepted destroy-enabled partition")
	}
}

func TestRequireBothConfirmations(t *testing.T) {
	for _, mode := range []Mode{WholeDisk, Partitions} {
		p := &Plan{Confirmation: Profile{Name: "test-host", Mode: mode}.Confirmation(), storage: storagePlan{mode: mode}}
		log := func(string) { t.Fatal("started executing an unconfirmed plan") }
		for _, inputs := range [][2]string{{"", p.Confirmation}, {ReviewConfirmation, ""}, {ReviewConfirmation, "ERASE other-host"}} {
			if _, err := p.Mount(context.Background(), inputs[0], inputs[1], log); err == nil || !strings.Contains(err.Error(), "both confirmations") {
				t.Fatalf("mode %s, input %v: got %v; want a confirmation error", mode, inputs, err)
			}
		}
		if err := p.Install(context.Background(), false, log); err == nil {
			t.Fatal("accepted an install before mounting")
		}
	}
}

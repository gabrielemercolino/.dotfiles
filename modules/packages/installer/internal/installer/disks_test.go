package installer

import (
	"strings"
	"testing"
)

func TestNixOSRelease(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  bool
	}{
		{"PRETTY_NAME=\"NixOS\"\nID=nixos\n", true},
		{"ID=\"nixos\"", true},
		{"ID='nixos'", true},
		{"# ID=nixos\nID_LIKE=nixos", false},
		{"ID=nixos-variant", false},
		{"ID='nixos '\n", false},
		{"ID=nixos\nID=nixos", false},
		{"ID=nixos\nID=other", false},
	} {
		if got := nixosRelease(tc.input); got != tc.want {
			t.Errorf("release %q: got %t, want %t", tc.input, got, tc.want)
		}
	}
}

func TestDiskMountTable(t *testing.T) {
	const data = `15 2 253:0 / /iso ro shared:3 - iso9660 /dev/mapper/ventoy ro
16 2 0:44 /@some\040subvolume /mnt/some\040path rw - btrfs /dev/nvme0n1p2 rw
17 2 0:55 / /mnt2 rw - tmpfs tmpfs rw
`
	mounts, err := parseDiskMounts(data)
	if err != nil {
		t.Fatal(err)
	}
	m, err := mounts.liveISO()
	if err != nil || m.majorMinor != "253:0" || m.source != "/dev/mapper/ventoy" {
		t.Fatalf("liveISO = %+v, %v", m, err)
	}
	if mounts[1].root != "/@some subvolume" || !atOrBelow(mounts[1].point, "/mnt") || atOrBelow(mounts[2].point, "/mnt") {
		t.Fatalf("unexpected mount parsing: %+v", mounts)
	}
	if _, err := mounts.exact("/mnt"); err == nil {
		t.Error("missing exact mount accepted")
	}
	if _, err := append(mounts, m).liveISO(); err == nil {
		t.Error("stacked /iso mount accepted")
	}
	if _, err := mounts[1:].liveISO(); err == nil {
		t.Error("missing /iso mount accepted")
	}
	tmpfs := mountTable{{point: "/iso", fsType: "tmpfs", root: "/"}}
	if _, err := tmpfs.liveISO(); err == nil {
		t.Error("non-ISO /iso mount accepted")
	}
	if _, err := parseDiskMounts(data + "invalid\n"); err == nil {
		t.Error("malformed mount table accepted")
	}
}

func TestExistingFilesystemLabels(t *testing.T) {
	d := &lsblkDisk{Name: "/dev/nvme0n1p1", MajorMinor: "259:1", Label: "MY_EFI", FSType: "vfat", UUID: "1234-ABCD"}
	other := &lsblkDisk{Name: "/dev/sda1", MajorMinor: "8:1", Label: "MY_DATA", FSType: "btrfs", UUID: "1234"}
	inventory := diskInventory{byNumber: map[string]*lsblkDisk{d.MajorMinor: d, other.MajorMinor: other}}
	if err := inventory.checkLabel("MY_EFI", "vfat", d); err != nil {
		t.Fatal(err)
	}
	if err := inventory.checkLabel("MY_DATA", "btrfs", other); err != nil {
		t.Fatal(err)
	}
	other.Label = "MY_EFI"
	if err := inventory.checkLabel("MY_EFI", "vfat", d); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Fatalf("duplicate label check: %v", err)
	}
	d.FSType = "btrfs"
	if err := inventory.checkLabel("MY_EFI", "vfat", d); err == nil || !strings.Contains(err.Error(), "vfat") {
		t.Fatalf("filesystem type check: %v", err)
	}
}

func TestLinuxDeviceNumber(t *testing.T) {
	if got := linuxDevNumber(0x0000000000100304); got != "3:260" {
		t.Fatalf("decoded device number %q", got)
	}
}

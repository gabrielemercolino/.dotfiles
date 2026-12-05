package installer

import (
	"slices"
	"testing"
)

func TestPartitionFormatArgs(t *testing.T) {
	for _, tc := range []struct {
		target diskTarget
		device string
		want   []string
	}{
		{diskTarget{label: "MY_EFI", format: "vfat"}, "/dev/nvme0n1p5", []string{"mkfs.vfat", "-F", "32", "-n", "MY_EFI", "/dev/nvme0n1p5"}},
		{diskTarget{label: "MY_DATA", format: "btrfs"}, "/dev/nvme0n1p6", []string{"mkfs.btrfs", "-f", "-L", "MY_DATA", "/dev/nvme0n1p6"}},
	} {
		disk := plannedDisk{target: tc.target, device: Device{Path: tc.device}}
		if got, err := disk.formatArgs(); err != nil || !slices.Equal(got, tc.want) {
			t.Errorf("format %s: got %v, %v; want %v", tc.target.label, got, err, tc.want)
		}
	}
	windows := plannedDisk{target: diskTarget{label: "WINDOWS", format: "ntfs"}, device: Device{Path: "/dev/nvme0n1p1"}}
	if _, err := windows.formatArgs(); err == nil {
		t.Fatal("accepted an unsupported filesystem")
	}
}

func TestSamePartitionAfterFormatting(t *testing.T) {
	before := plannedDisk{
		target: diskTarget{path: "/dev/disk/by-label/MY_DATA", label: "MY_DATA", format: "btrfs"},
		device: Device{Path: "/dev/nvme0n1p6", MajorMinor: "259:6", DiskSequence: "2", UUID: "old", PartUUID: "same"},
	}
	after := before
	after.device.UUID = "new"
	if !before.samePartition(after) {
		t.Fatal("rejected a new filesystem UUID on the same partition")
	}
	otherTarget := after
	otherTarget.target.path = "/dev/disk/by-label/OTHER"
	if before.samePartition(otherTarget) {
		t.Fatal("accepted a different configured target")
	}
	after.device.PartUUID = "different"
	if before.samePartition(after) {
		t.Fatal("accepted a different partition")
	}
}

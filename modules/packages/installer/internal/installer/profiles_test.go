package installer

import (
	"slices"
	"testing"
)

func TestDiscoverProfilesFromDisko(t *testing.T) {
	const data = "/dev/disk/by-label/MY_DATA"
	disk := diskConfig{Device: "/dev/sda", ContentDevice: "/dev/sda", Type: "gpt", Destroy: true}
	part := diskConfig{Device: data, ContentDevice: data, Type: "btrfs", Format: "btrfs"}
	layout := func(disks ...diskConfig) *hostConfig {
		cfg := &hostConfig{
			Root: mountRoot,
			Key:  keyFile,
			Mounts: map[string]string{
				"/": "tmpfs", "/persistent": data,
			},
			Disks: make(map[string]diskConfig),
		}
		for _, d := range disks {
			cfg.Disks[d.Device] = d
		}
		return cfg
	}
	protected := disk
	protected.Destroy = false
	unprotectedPart := part
	unprotectedPart.Destroy = true
	got := discoverProfiles(map[string]*hostConfig{
		"no-disko":         nil,
		"empty":            layout(),
		"mixed":            layout(disk, part),
		"protected-disk":   layout(protected),
		"unprotected-part": layout(unprotectedPart),
		"dual-boot":        layout(part),
		"fresh-disk":       layout(disk),
	})
	want := []Profile{{Name: "dual-boot", Mode: Partitions}, {Name: "fresh-disk", Mode: WholeDisk}}
	if !slices.Equal(got, want) {
		t.Fatalf("discovered %v; want %v", got, want)
	}
}

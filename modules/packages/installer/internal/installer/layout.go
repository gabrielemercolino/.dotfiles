package installer

import (
	"fmt"
	"maps"
	"path/filepath"
	"slices"
)

type diskConfig struct {
	Device, ContentDevice, Type, Format string
	Destroy                             bool
}

type diskTarget struct {
	path, label, format string
}

type mountLayout map[string]string

type hostConfig struct {
	Root         string
	Disks        map[string]diskConfig
	OtherDevices bool
	Mounts       mountLayout
	Key          string
	Secret       string
}

// Mode is inferred once and validated without falling back to another mode.
func (c hostConfig) mode() Mode {
	for _, d := range c.Disks {
		if d.Destroy {
			return WholeDisk
		}
	}
	return Partitions
}

func (c hostConfig) targets(mode Mode) ([]diskTarget, error) {
	if c.Root != mountRoot || c.Key != keyFile || c.Mounts["/"] != "tmpfs" || !isDevPath(c.Mounts["/persistent"]) {
		return nil, fmt.Errorf("unsupported mount layout or age key destination")
	}
	if len(c.Disks) == 0 || c.OtherDevices {
		return nil, fmt.Errorf("installer requires Disko disk targets without auxiliary block devices")
	}
	byPath := make(map[string]bool)
	targets := make([]diskTarget, 0, len(c.Disks))
	for _, name := range slices.Sorted(maps.Keys(c.Disks)) {
		d := c.Disks[name]
		if byPath[d.Device] {
			return nil, fmt.Errorf("invalid or duplicate Disko target %q", name)
		}
		target, err := d.target(name, mode)
		if err != nil {
			return nil, err
		}
		byPath[d.Device] = true
		targets = append(targets, target)
	}
	if mode == Partitions {
		if err := c.Mounts.checkPartitionSources(byPath); err != nil {
			return nil, err
		}
	}
	return targets, nil
}

func (d diskConfig) target(name string, mode Mode) (diskTarget, error) {
	if !isDevPath(d.Device) || filepath.Clean(d.Device) != d.Device || d.ContentDevice != d.Device {
		return diskTarget{}, fmt.Errorf("invalid or duplicate Disko target %q", name)
	}
	switch mode {
	case WholeDisk:
		if d.Type != "gpt" || !d.Destroy {
			return diskTarget{}, fmt.Errorf("whole-disk target %q must be a GPT layout with destroy enabled", name)
		}
		return diskTarget{path: d.Device}, nil
	case Partitions:
		if filepath.Dir(d.Device) != "/dev/disk/by-label" || d.Destroy ||
			!(d.Type == "filesystem" && d.Format == "vfat" || d.Type == "btrfs" && d.Format == "btrfs") {
			return diskTarget{}, fmt.Errorf("partition target %q must be an existing labeled vfat or Btrfs filesystem with destroy disabled", name)
		}
		return diskTarget{path: d.Device, label: filepath.Base(d.Device), format: d.Format}, nil
	default:
		return diskTarget{}, fmt.Errorf("unsupported installation mode %q", mode)
	}
}

func (m mountLayout) checkPartitionSources(targets map[string]bool) error {
	mounted := make(map[string]bool)
	for mount, device := range m {
		if mount == "/" {
			continue
		}
		if !targets[device] {
			return fmt.Errorf("mount %s is outside the configured partition targets", mount)
		}
		mounted[device] = true
	}
	if len(mounted) != len(targets) {
		return fmt.Errorf("not all partition targets have configured mounts")
	}
	return nil
}

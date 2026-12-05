package installer

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
)

// A planned disk keeps the configured target and its inspected identity together.
type plannedDisk struct {
	target diskTarget
	device Device
}

func (d plannedDisk) summary() string {
	line := d.device.Path + " · " + d.device.Size
	if d.target.label != "" {
		return line + " · " + d.target.label + " (" + d.target.format + ")"
	}
	if d.device.Model != "" {
		return line + " · " + d.device.Model
	}
	return line
}

func (d plannedDisk) samePartition(other plannedDisk) bool {
	// mkfs changes the filesystem UUID, but must not change the partition.
	d.device.UUID, other.device.UUID = "", ""
	return d == other
}

type storagePlan struct {
	mode    Mode
	disks   []plannedDisk
	mounts  mountLayout
	program string
}

func prepareStorage(ctx context.Context, host flakeHost, mounts mountLayout, mode Mode, targets []diskTarget, log func(string)) (storagePlan, error) {
	p := storagePlan{mode: mode, mounts: mounts, disks: make([]plannedDisk, len(targets))}
	for i, target := range targets {
		p.disks[i].target = target
	}
	disks, err := p.inspect(ctx)
	if err != nil {
		return storagePlan{}, err
	}
	p.disks = disks
	log("→ Building the Disko script without running it")
	p.program, err = host.buildDisko(ctx, mode)
	if err != nil {
		return storagePlan{}, err
	}
	return p, nil
}

func (p storagePlan) summary() []string {
	lines := make([]string, len(p.disks))
	for i, disk := range p.disks {
		lines[i] = disk.summary()
	}
	return lines
}

func (p storagePlan) inspect(ctx context.Context) ([]plannedDisk, error) {
	if len(p.disks) == 0 {
		return nil, fmt.Errorf("no configured disk targets")
	}
	inventory, err := readDiskInventory(ctx)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	disks := make([]plannedDisk, 0, len(p.disks))
	for _, disk := range p.disks {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		device, err := inventory.inspect(disk.target, p.mode)
		if err != nil {
			return nil, fmt.Errorf("inspect %s: %w", disk.target.path, err)
		}
		if seen[device.MajorMinor] {
			return nil, fmt.Errorf("duplicate configured target %s", disk.target.path)
		}
		seen[device.MajorMinor] = true
		disks = append(disks, plannedDisk{target: disk.target, device: device})
	}
	return disks, nil
}

func (p storagePlan) mount(ctx context.Context, log func(string)) error {
	disks, err := p.inspect(ctx)
	if err != nil {
		return err
	}
	if !slices.Equal(disks, p.disks) {
		return fmt.Errorf("the target devices changed after confirmation")
	}
	args := []string{"-n", "--", p.program}
	switch p.mode {
	case WholeDisk:
		log("→ Disko: erasing, partitioning and mounting the confirmed disks")
		args = append(args, "--yes-wipe-all-disks")
	case Partitions:
		if err := p.reformatPartitions(ctx, log); err != nil {
			return err
		}
		log("→ Disko: preparing and mounting the new filesystems")
	default:
		return fmt.Errorf("unsupported installation mode %q", p.mode)
	}
	if err := stream(exec.CommandContext(ctx, "sudo", args...), log); err != nil {
		return err
	}
	return p.mounts.verify(ctx)
}

func (p storagePlan) reformatPartitions(ctx context.Context, log func(string)) error {
	if err := p.formatPartitions(ctx, log); err != nil {
		return err
	}
	formatted, err := p.inspect(ctx)
	if err != nil {
		return err
	}
	if !slices.EqualFunc(p.disks, formatted, plannedDisk.samePartition) {
		return fmt.Errorf("the target partitions changed after formatting")
	}
	return nil
}

package installer

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

func (d plannedDisk) formatArgs() ([]string, error) {
	target, device := d.target, d.device.Path
	switch target.format {
	case "vfat":
		return []string{"mkfs.vfat", "-F", "32", "-n", target.label, device}, nil
	case "btrfs":
		return []string{"mkfs.btrfs", "-f", "-L", target.label, device}, nil
	default:
		return nil, fmt.Errorf("unsupported filesystem %q for %s", target.format, target.path)
	}
}

type partitionFormat struct {
	disk plannedDisk
	args []string
}

// Format the inspected partition nodes, not the label symlinks which may
// disappear during mkfs. Disko's destroy stage is never used for these targets.
func (p storagePlan) formatPartitions(ctx context.Context, log func(string)) error {
	udev, err := exec.LookPath("udevadm")
	if err != nil {
		return fmt.Errorf("udevadm is required to refresh the filesystem labels: %w", err)
	}
	commands := make([]partitionFormat, 0, len(p.disks))
	for _, disk := range p.disks {
		args, err := disk.formatArgs()
		if err != nil {
			return err
		}
		args[0], err = exec.LookPath(args[0])
		if err != nil {
			return err
		}
		commands = append(commands, partitionFormat{disk: disk, args: args})
	}
	for _, command := range commands {
		if err := command.run(ctx, udev, log); err != nil {
			return err
		}
	}
	return nil
}

func (f partitionFormat) run(ctx context.Context, udev string, log func(string)) error {
	device := f.disk.device.Path
	log("→ Formatting " + device + " (" + f.disk.target.label + ")")
	if err := stream(exec.CommandContext(ctx, "sudo", append([]string{"-n", "--"}, f.args...)...), log); err != nil {
		return fmt.Errorf("format %s: %w", device, err)
	}
	return f.refreshLabel(ctx, udev, log)
}

func (f partitionFormat) refreshLabel(ctx context.Context, udev string, log func(string)) error {
	device := f.disk.device.Path
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if err := stream(exec.CommandContext(ctx, "sudo", "-n", "--", udev, "trigger",
		"--action=change", "--settle", device), log); err != nil {
		return fmt.Errorf("refresh filesystem label for %s: %w", device, err)
	}
	return nil
}

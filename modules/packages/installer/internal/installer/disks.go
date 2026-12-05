package installer

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Device is a comparable snapshot of one configured target, in caller order.
// DiskSequence identifies the kernel disk instance even if a node is reused.
type Device struct {
	Path, Size, Model, MajorMinor string
	DiskSequence, UUID, PartUUID  string
	Sectors, StartSector          string
}

type diskInventory struct {
	byNumber   map[string]*lsblkDisk
	isoBacking map[string]bool
	swaps      map[string]bool
	mounts     mountTable
}

func readDiskInventory(ctx context.Context) (diskInventory, error) {
	if err := checkMountDir(); err != nil {
		return diskInventory{}, err
	}
	mounts, err := readMounts()
	if err != nil {
		return diskInventory{}, err
	}
	for _, m := range mounts {
		if atOrBelow(m.point, mountRoot) {
			return diskInventory{}, fmt.Errorf("existing mount at %s; unmount the installation tree first", m.point)
		}
	}
	iso, err := mounts.liveISO()
	if err != nil {
		return diskInventory{}, err
	}
	backing, err := isoBacking(iso.majorMinor)
	if err != nil {
		return diskInventory{}, err
	}
	byNumber, err := readDiskTree(ctx)
	if err != nil {
		return diskInventory{}, err
	}
	swaps, err := mounts.swapDevices()
	if err != nil {
		return diskInventory{}, err
	}
	return diskInventory{byNumber: byNumber, isoBacking: backing, swaps: swaps, mounts: mounts}, nil
}

func (i diskInventory) inspect(target diskTarget, mode Mode) (Device, error) {
	real, number, err := resolveBlock(target.path)
	if err != nil {
		return Device{}, err
	}
	d := i.byNumber[number]
	if d == nil {
		return Device{}, fmt.Errorf("%s is missing from lsblk", real)
	}
	if diskPath, diskNumber, err := resolveBlock(d.Name); err != nil || diskPath != real || diskNumber != number {
		return Device{}, fmt.Errorf("%s does not match the lsblk device %s (%s)", real, d.Name, number)
	}
	wholeDisk := mode == WholeDisk
	wantType := "part"
	if wholeDisk {
		wantType = "disk"
	}
	if d.Type != wantType {
		return Device{}, fmt.Errorf("%s is type %s, expected %s", real, d.Type, wantType)
	}
	if *d.ReadOnly {
		return Device{}, fmt.Errorf("%s is read-only", real)
	}
	if !wholeDisk {
		if err := i.checkLabel(target.label, target.format, d); err != nil {
			return Device{}, err
		}
	}
	if err := i.checkBusy(d); err != nil {
		return Device{}, err
	}
	dir, err := diskSysfs(number)
	if err != nil {
		return Device{}, err
	}
	dev := Device{Path: real, Size: d.Size, Model: strings.TrimSpace(d.Model), MajorMinor: number, UUID: d.UUID, PartUUID: d.PartUUID}
	dev.Sectors, err = sysfsDiskValue(dir, "size")
	if err != nil || dev.Sectors == "0" {
		return Device{}, fmt.Errorf("could not determine a nonzero device size for %s", real)
	}
	if !wholeDisk {
		dev.StartSector, err = sysfsDiskValue(dir, "start")
		if err != nil {
			return Device{}, err
		}
		dir = filepath.Dir(dir)
		parent, err := sysfsDiskValue(dir, "dev")
		if err != nil {
			return Device{}, err
		}
		if disk := i.byNumber[parent]; disk != nil && dev.Model == "" {
			dev.Model = strings.TrimSpace(disk.Model)
		}
	}
	dev.DiskSequence, err = sysfsDiskValue(dir, "diskseq")
	if err != nil {
		return Device{}, fmt.Errorf("read kernel disk identity: %w", err)
	}
	return dev, nil
}

func (i diskInventory) checkLabel(label, format string, d *lsblkDisk) error {
	if label == "" || d.Label != label || d.FSType != format || d.UUID == "" {
		return fmt.Errorf("%s must have an identifiable %s filesystem labeled %s (got %q, label %q, UUID %q)", d.Name, format, label, d.FSType, d.Label, d.UUID)
	}
	for _, other := range i.byNumber {
		if other.MajorMinor != d.MajorMinor && other.Label == label {
			return fmt.Errorf("duplicate filesystem label %s on %s and %s", label, d.Name, other.Name)
		}
	}
	return nil
}

func (i diskInventory) checkBusy(d *lsblkDisk) error {
	if i.isoBacking[d.MajorMinor] {
		return fmt.Errorf("%s backs the running live ISO", d.Name)
	}
	if i.swaps[d.MajorMinor] {
		return fmt.Errorf("%s is in use as swap", d.Name)
	}
	for _, point := range d.Mountpoints {
		if point != "" {
			return fmt.Errorf("%s is mounted at %s", d.Name, point)
		}
	}
	for _, m := range i.mounts {
		if m.majorMinor == d.MajorMinor {
			return fmt.Errorf("%s is mounted at %s", d.Name, m.point)
		}
		// Btrfs mountinfo uses an anonymous device number; only the
		// source tells us which block device was mounted.
		if m.fsType == "btrfs" {
			id, err := blockMountSource(m.source)
			if err != nil {
				return fmt.Errorf("identify backing device of Btrfs mount %s: %w", m.point, err)
			}
			if id == d.MajorMinor {
				return fmt.Errorf("%s is mounted at %s", d.Name, m.point)
			}
		}
	}
	dir, err := diskSysfs(d.MajorMinor)
	if err != nil {
		return err
	}
	holders, err := os.ReadDir(filepath.Join(dir, "holders"))
	if err != nil {
		return fmt.Errorf("check holders of %s: %w", d.Name, err)
	}
	if len(holders) != 0 {
		return fmt.Errorf("%s is held by %s", d.Name, holders[0].Name())
	}
	for child := range d.Children {
		if err := i.checkBusy(&d.Children[child]); err != nil {
			return err
		}
		if d.Type != "disk" || d.Children[child].Type != "part" {
			return fmt.Errorf("%s has an active dependent block device %s", d.Name, d.Children[child].Name)
		}
	}
	return nil
}

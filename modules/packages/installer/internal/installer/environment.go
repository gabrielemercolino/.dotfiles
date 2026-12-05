package installer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func checkLive(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	release, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return fmt.Errorf("read /etc/os-release: %w", err)
	}
	if !nixosRelease(string(release)) {
		return errors.New("the installer requires ID=nixos in /etc/os-release")
	}
	efi, err := os.Stat("/sys/firmware/efi")
	if err != nil || !efi.IsDir() {
		return errors.New("the installer requires booting the NixOS ISO in UEFI mode (/sys/firmware/efi missing or inaccessible)")
	}
	mounts, err := readMounts()
	if err != nil {
		return err
	}
	_, err = mounts.liveISO()
	return err
}

func nixosRelease(release string) bool {
	count := 0
	for _, line := range strings.Split(release, "\n") {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "ID="); ok {
			count++
			switch strings.TrimSpace(value) {
			case "nixos", `"nixos"`, "'nixos'":
			default:
				return false
			}
		}
	}
	return count == 1
}

func (mounts mountTable) liveISO() (diskMount, error) {
	m, err := mounts.exact("/iso")
	if err != nil {
		return diskMount{}, fmt.Errorf("expected the NixOS live ISO mounted at /iso: %w", err)
	}
	if m.fsType != "iso9660" || m.root != "/" {
		return diskMount{}, errors.New("expected a stock NixOS iso9660 filesystem mounted at /iso")
	}
	return m, nil
}

// The kernel's /iso device number is authoritative even when mountinfo names
// /dev/root. A hybrid image may use a whole disk or a partition. Ventoy's
// device-mapper target exposes its backing partition(s) as sysfs slaves.
func isoBacking(number string) (map[string]bool, error) {
	visited := make(map[string]bool)
	active := make(map[string]bool)
	var walk func(string) error
	walk = func(id string) error {
		if active[id] {
			return fmt.Errorf("cycle at block device %s", id)
		}
		if visited[id] {
			return nil
		}
		visited[id], active[id] = true, true
		defer delete(active, id)
		dir, err := diskSysfs(id)
		if err != nil {
			return err
		}
		if part, err := sysfsPartition(dir); err != nil {
			return err
		} else if part {
			parent, err := sysfsDiskValue(filepath.Dir(dir), "dev")
			if err != nil {
				return err
			}
			return walk(parent)
		}
		slaves, err := os.ReadDir(filepath.Join(dir, "slaves"))
		if err != nil {
			return err
		}
		if len(slaves) == 0 && strings.HasPrefix(dir, "/sys/devices/virtual/") {
			return fmt.Errorf("virtual device %s has no traceable block backing (including loop-backed ISOs)", id)
		}
		for _, entry := range slaves {
			slave, err := sysfsDiskValue(filepath.Join(dir, "slaves", entry.Name()), "dev")
			if err != nil {
				return err
			}
			if err := walk(slave); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(number); err != nil {
		return nil, fmt.Errorf("cannot prove the /iso backing is safe to exclude: %w", err)
	}
	return visited, nil
}

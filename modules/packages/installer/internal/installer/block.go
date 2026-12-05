package installer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func validDiskNumber(number string) bool {
	major, minor, ok := strings.Cut(number, ":")
	if !ok {
		return false
	}
	_, a := strconv.ParseUint(major, 10, 32)
	_, b := strconv.ParseUint(minor, 10, 32)
	return a == nil && b == nil
}

func diskSysfs(number string) (string, error) {
	if !validDiskNumber(number) {
		return "", fmt.Errorf("invalid block device number %q", number)
	}
	return filepath.EvalSymlinks(filepath.Join("/sys/dev/block", number))
}

func sysfsDiskValue(dir, attr string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, attr))
	if err != nil {
		return "", err
	}
	v := strings.TrimSpace(string(b))
	if v == "" {
		return "", fmt.Errorf("empty %s for %s", attr, dir)
	}
	return v, nil
}

func sysfsPartition(dir string) (bool, error) {
	_, err := os.Stat(filepath.Join(dir, "partition"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

type lsblkDisk struct {
	Name        string      `json:"name"`
	Type        string      `json:"type"`
	Size        string      `json:"size"`
	Model       string      `json:"model"`
	MajorMinor  string      `json:"maj:min"`
	Mountpoints []string    `json:"mountpoints"`
	FSType      string      `json:"fstype"`
	Label       string      `json:"label"`
	UUID        string      `json:"uuid"`
	PartUUID    string      `json:"partuuid"`
	ReadOnly    *bool       `json:"ro"`
	Children    []lsblkDisk `json:"children"`
}

func readDiskTree(ctx context.Context) (map[string]*lsblkDisk, error) {
	cmd := exec.CommandContext(ctx, "lsblk", "--json", "--paths", "--tree", "--all",
		"--output", "NAME,TYPE,SIZE,MODEL,MAJ:MIN,MOUNTPOINTS,FSTYPE,LABEL,UUID,PARTUUID,RO")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return nil, fmt.Errorf("lsblk: %w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("lsblk: %w", err)
	}
	var tree struct {
		Roots []lsblkDisk `json:"blockdevices"`
	}
	if err := json.Unmarshal(out, &tree); err != nil {
		return nil, fmt.Errorf("parse lsblk output: %w", err)
	}
	if tree.Roots == nil {
		return nil, errors.New("lsblk did not report a block device tree")
	}
	byNumber := make(map[string]*lsblkDisk)
	var index func([]lsblkDisk) error
	index = func(nodes []lsblkDisk) error {
		for i := range nodes {
			d := &nodes[i]
			if !validDiskNumber(d.MajorMinor) || !isDevPath(d.Name) || d.Type == "" || d.Size == "" || d.ReadOnly == nil {
				return fmt.Errorf("incomplete lsblk record for %q", d.Name)
			}
			// Layered devices can be shown below more than one parent.
			byNumber[d.MajorMinor] = d
			if err := index(d.Children); err != nil {
				return err
			}
		}
		return nil
	}
	return byNumber, index(tree.Roots)
}

func isDevPath(path string) bool {
	return strings.HasPrefix(filepath.Clean(path), "/dev/")
}

func resolveBlock(path string) (real, number string, err error) {
	if !isDevPath(path) {
		return "", "", fmt.Errorf("not a /dev path: %q", path)
	}
	real, err = filepath.EvalSymlinks(path)
	if err != nil {
		return "", "", err
	}
	if !isDevPath(real) {
		return "", "", fmt.Errorf("%q resolves outside /dev", path)
	}
	st, err := os.Stat(real)
	if err != nil {
		return "", "", err
	}
	if st.Mode()&(os.ModeDevice|os.ModeCharDevice) != os.ModeDevice {
		return "", "", fmt.Errorf("%q is not a block device", real)
	}
	return real, linuxDevNumber(uint64(st.Sys().(*syscall.Stat_t).Rdev)), nil
}

func linuxDevNumber(dev uint64) string {
	major := (dev>>8)&0xfff | (dev>>32)&0xfffff000
	minor := dev&0xff | (dev>>12)&0xffffff00
	return fmt.Sprintf("%d:%d", major, minor)
}

package installer

import (
	"bufio"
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

// Device is a comparable snapshot of one configured target, in caller order.
// DiskSequence identifies the kernel disk instance even if a node is reused.
type Device struct {
	Path, Size, Model, MajorMinor string
	DiskSequence, UUID, PartUUID  string
	Sectors, StartSector          string
}

const installMount = "/mnt"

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
	_, err = liveISO(mounts)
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

type diskMount struct {
	point, source, fsType, majorMinor, root string
}

// procfs escapes these characters in mountinfo and swaps paths.
var procPath = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

func readMounts() ([]diskMount, error) {
	data, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return nil, fmt.Errorf("read mount table: %w", err)
	}
	mounts, err := parseDiskMounts(string(data))
	if err != nil {
		return nil, fmt.Errorf("read mount table: %w", err)
	}
	return mounts, nil
}

func parseDiskMounts(data string) ([]diskMount, error) {
	var mounts []diskMount
	s := bufio.NewScanner(strings.NewReader(data))
	s.Buffer(make([]byte, 4096), 1024*1024)
	for s.Scan() {
		left, right, ok := strings.Cut(s.Text(), " - ")
		a, b := strings.Split(left, " "), strings.Split(right, " ")
		if !ok || len(a) < 6 || len(b) != 3 || !validDiskNumber(a[2]) || !filepath.IsAbs(a[4]) {
			return nil, errors.New("invalid mountinfo record")
		}
		mounts = append(mounts, diskMount{
			majorMinor: a[2], root: procPath.Replace(a[3]), point: procPath.Replace(a[4]),
			fsType: b[0], source: procPath.Replace(b[1]),
		})
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(mounts) == 0 {
		return nil, errors.New("mount table is empty")
	}
	return mounts, nil
}

func validDiskNumber(number string) bool {
	major, minor, ok := strings.Cut(number, ":")
	if !ok {
		return false
	}
	_, a := strconv.ParseUint(major, 10, 32)
	_, b := strconv.ParseUint(minor, 10, 32)
	return a == nil && b == nil
}

func exactDiskMount(mounts []diskMount, path string) (diskMount, error) {
	var found diskMount
	for _, m := range mounts {
		if m.point == path {
			if found.point != "" {
				return diskMount{}, fmt.Errorf("multiple mounts at %s", path)
			}
			found = m
		}
	}
	if found.point == "" {
		return diskMount{}, fmt.Errorf("no mount at %s", path)
	}
	return found, nil
}

func liveISO(mounts []diskMount) (diskMount, error) {
	m, err := exactDiskMount(mounts, "/iso")
	if err != nil {
		return diskMount{}, fmt.Errorf("expected the NixOS live ISO mounted at /iso: %w", err)
	}
	if m.fsType != "iso9660" || m.root != "/" {
		return diskMount{}, errors.New("expected a stock NixOS iso9660 filesystem mounted at /iso")
	}
	return m, nil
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

func atOrBelow(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+"/")
}

func checkMountDir() error {
	st, err := os.Lstat(installMount)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("check %s: %w", installMount, err)
	}
	if !st.IsDir() {
		return fmt.Errorf("%s must be a real directory, not a symlink or other file", installMount)
	}
	return nil
}

func inspectDisks(ctx context.Context, targets []string, wholeDisk bool) ([]Device, error) {
	if len(targets) == 0 {
		return nil, errors.New("no configured disk targets")
	}
	if err := checkMountDir(); err != nil {
		return nil, err
	}
	mounts, err := readMounts()
	if err != nil {
		return nil, err
	}
	for _, m := range mounts {
		if atOrBelow(m.point, installMount) {
			return nil, fmt.Errorf("existing mount at %s; unmount the installation tree first", m.point)
		}
	}
	iso, err := liveISO(mounts)
	if err != nil {
		return nil, err
	}
	backing, err := isoBacking(iso.majorMinor)
	if err != nil {
		return nil, err
	}
	byNumber, err := readDiskTree(ctx)
	if err != nil {
		return nil, err
	}
	swaps, err := diskSwaps(mounts)
	if err != nil {
		return nil, err
	}
	seen := make(map[string]bool)
	devices := make([]Device, 0, len(targets))
	for _, target := range targets {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		device, err := inspectDisk(target, wholeDisk, byNumber, backing, swaps, mounts)
		if err != nil {
			return nil, fmt.Errorf("inspect %s: %w", target, err)
		}
		if seen[device.MajorMinor] {
			return nil, fmt.Errorf("duplicate configured target %s", target)
		}
		seen[device.MajorMinor] = true
		devices = append(devices, device)
	}
	return devices, nil
}

func inspectDisk(target string, wholeDisk bool, byNumber map[string]*lsblkDisk, backing, swaps map[string]bool, mounts []diskMount) (Device, error) {
	real, number, err := resolveBlock(target)
	if err != nil {
		return Device{}, err
	}
	d := byNumber[number]
	if d == nil {
		return Device{}, fmt.Errorf("%s is missing from lsblk", real)
	}
	if diskPath, diskNumber, err := resolveBlock(d.Name); err != nil || diskPath != real || diskNumber != number {
		return Device{}, fmt.Errorf("%s does not match the lsblk device %s (%s)", real, d.Name, number)
	}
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
		if err := checkInstallLabel(filepath.Base(target), d, byNumber); err != nil {
			return Device{}, err
		}
	}
	if err := checkDiskBusy(d, backing, swaps, mounts); err != nil {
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
		if disk := byNumber[parent]; disk != nil && dev.Model == "" {
			dev.Model = strings.TrimSpace(disk.Model)
		}
	}
	dev.DiskSequence, err = sysfsDiskValue(dir, "diskseq")
	if err != nil {
		return Device{}, fmt.Errorf("read kernel disk identity: %w", err)
	}
	return dev, nil
}

func checkInstallLabel(label string, d *lsblkDisk, byNumber map[string]*lsblkDisk) error {
	var format string
	switch label {
	case "NIXOS_BOOT":
		format = "vfat"
	case "NIXOS_ROOT":
		format = "btrfs"
	default:
		return fmt.Errorf("unexpected existing filesystem label %q", label)
	}
	if d.Label != label || d.FSType != format || d.UUID == "" {
		return fmt.Errorf("%s must have an identifiable %s filesystem labeled %s (got %q, label %q, UUID %q)", d.Name, format, label, d.FSType, d.Label, d.UUID)
	}
	for _, other := range byNumber {
		if other.MajorMinor != d.MajorMinor && other.Label == label {
			return fmt.Errorf("duplicate filesystem label %s on %s and %s", label, d.Name, other.Name)
		}
	}
	return nil
}

func blockMountSource(source string) (string, error) {
	if i := strings.LastIndex(source, "[/"); i >= 0 && strings.HasSuffix(source, "]") {
		// findmnt formats a filesystem root as SOURCE[/subvolume].
		source = source[:i]
	}
	_, number, err := resolveBlock(source)
	return number, err
}

func checkDiskBusy(d *lsblkDisk, backing, swaps map[string]bool, mounts []diskMount) error {
	if backing[d.MajorMinor] {
		return fmt.Errorf("%s backs the running live ISO", d.Name)
	}
	if swaps[d.MajorMinor] {
		return fmt.Errorf("%s is in use as swap", d.Name)
	}
	for _, point := range d.Mountpoints {
		if point != "" {
			return fmt.Errorf("%s is mounted at %s", d.Name, point)
		}
	}
	for _, m := range mounts {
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
	for i := range d.Children {
		if err := checkDiskBusy(&d.Children[i], backing, swaps, mounts); err != nil {
			return err
		}
		if d.Type != "disk" || d.Children[i].Type != "part" {
			return fmt.Errorf("%s has an active dependent block device %s", d.Name, d.Children[i].Name)
		}
	}
	return nil
}

func diskSwaps(mounts []diskMount) (map[string]bool, error) {
	data, err := os.ReadFile("/proc/swaps")
	if err != nil {
		return nil, fmt.Errorf("read active swaps: %w", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(strings.Fields(lines[0])) != 5 || strings.Fields(lines[0])[0] != "Filename" {
		return nil, errors.New("invalid /proc/swaps header")
	}
	used := make(map[string]bool)
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) != 5 {
			return nil, errors.New("invalid /proc/swaps entry")
		}
		path := procPath.Replace(fields[0])
		switch fields[1] {
		case "partition":
			_, number, err := resolveBlock(path)
			if err != nil {
				return nil, fmt.Errorf("identify active swap %s: %w", path, err)
			}
			used[number] = true
		case "file":
			st, err := os.Stat(path)
			if err != nil {
				return nil, fmt.Errorf("identify active swapfile %s: %w", path, err)
			}
			number := linuxDevNumber(uint64(st.Sys().(*syscall.Stat_t).Dev))
			used[number] = true
			found := false
			for _, m := range mounts {
				if m.majorMinor != number {
					continue
				}
				found = true
				if isDevPath(m.source) {
					backing, err := blockMountSource(m.source)
					if err != nil {
						return nil, fmt.Errorf("identify active swapfile %s backing: %w", path, err)
					}
					used[backing] = true
				}
			}
			if !found {
				return nil, fmt.Errorf("cannot identify the filesystem of active swapfile %s", path)
			}
		default:
			return nil, fmt.Errorf("unknown active swap type %q for %s", fields[1], path)
		}
	}
	return used, nil
}

// verifyTargetMounts checks the exact mountpoints, not merely the filesystem
// containing each path. Never let a symlink redirect an installation mount.
func verifyTargetMounts(ctx context.Context, mounts map[string]string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if mounts["/"] != "tmpfs" {
		return errors.New("configured root filesystem must be tmpfs")
	}
	if err := checkMountDir(); err != nil {
		return err
	}
	table, err := readMounts()
	if err != nil {
		return err
	}
	root, err := exactDiskMount(table, installMount)
	if err != nil {
		return err
	}
	if root.fsType != "tmpfs" || root.source != "tmpfs" || root.root != "/" {
		return fmt.Errorf("expected tmpfs at %s, got %s (%s)", installMount, root.source, root.fsType)
	}
	for target, source := range mounts {
		if err := ctx.Err(); err != nil {
			return err
		}
		if target == "/" {
			continue
		}
		if !filepath.IsAbs(target) || filepath.Clean(target) != target {
			return fmt.Errorf("invalid configured mountpoint %q", target)
		}
		path := filepath.Join(installMount, target)
		real, err := filepath.EvalSymlinks(path)
		if err != nil {
			return fmt.Errorf("resolve target mountpoint %s: %w", path, err)
		}
		if real != path {
			return fmt.Errorf("target mountpoint %s resolves to %s", path, real)
		}
		m, err := exactDiskMount(table, path)
		if err != nil {
			return err
		}
		_, expected, err := resolveBlock(source)
		if err != nil {
			return fmt.Errorf("resolve expected source for %s: %w", path, err)
		}
		actual, err := blockMountSource(m.source)
		if err != nil || actual != expected || (m.fsType != "btrfs" && m.majorMinor != expected) {
			return fmt.Errorf("%s has source %s (%s); expected %s (%s)", path, m.source, m.majorMinor, source, expected)
		}
	}
	return nil
}

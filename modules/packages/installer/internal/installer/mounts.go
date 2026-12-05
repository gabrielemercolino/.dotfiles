package installer

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

type mountTable []diskMount

type diskMount struct {
	point, source, fsType, majorMinor, root string
}

// procfs escapes these characters in mountinfo and swaps paths.
var procPath = strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)

func readMounts() (mountTable, error) {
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

func parseDiskMounts(data string) (mountTable, error) {
	var mounts mountTable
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

func (mounts mountTable) exact(path string) (diskMount, error) {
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

func atOrBelow(path, dir string) bool {
	return path == dir || strings.HasPrefix(path, dir+"/")
}

func checkMountDir() error {
	st, err := os.Lstat(mountRoot)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("check %s: %w", mountRoot, err)
	}
	if !st.IsDir() {
		return fmt.Errorf("%s must be a real directory, not a symlink or other file", mountRoot)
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

func (mounts mountTable) swapDevices() (map[string]bool, error) {
	data, err := os.ReadFile("/proc/swaps")
	if err != nil {
		return nil, fmt.Errorf("read active swaps: %w", err)
	}
	swapTable := strings.TrimSpace(string(data))
	lines := strings.Split(swapTable, "\n")
	header := strings.Fields(lines[0])
	if len(header) != 5 || header[0] != "Filename" {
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

// verify checks exact mountpoints and rejects symlinks in the mount paths.
func (mounts mountLayout) verify(ctx context.Context) error {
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
	root, err := table.exact(mountRoot)
	if err != nil {
		return err
	}
	if root.fsType != "tmpfs" || root.source != "tmpfs" || root.root != "/" {
		return fmt.Errorf("expected tmpfs at %s, got %s (%s)", mountRoot, root.source, root.fsType)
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
		path := filepath.Join(mountRoot, target)
		real, err := filepath.EvalSymlinks(path)
		if err != nil {
			return fmt.Errorf("resolve target mountpoint %s: %w", path, err)
		}
		if real != path {
			return fmt.Errorf("target mountpoint %s resolves to %s", path, real)
		}
		m, err := table.exact(path)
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

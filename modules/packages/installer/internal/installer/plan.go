package installer

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	mountRoot = "/mnt"
	keyFile   = "/persistent/sops/age/keys.txt"
)

type diskConfig struct {
	Device  string
	Destroy bool
	Type    string
}

type hostConfig struct {
	Root   string
	Disks  map[string]diskConfig
	Mounts map[string]string
	Key    string
	Secret string
}

// Plan binds the confirmation to a flake snapshot and the inspected devices.
type Plan struct {
	Confirmation string
	Summary      []string

	snapshot string
	host     string
	whole    bool
	targets  []string
	devices  []Device
	mounts   map[string]string
	program  string
	install  string
	key      []byte
	mounted  bool
}

func Prepare(ctx context.Context, repo, host, agePath string, log func(string)) (*Plan, error) {
	if host != "chromebook" && host != "mini-pc" {
		return nil, fmt.Errorf("unsupported host: %s", host)
	}
	if err := checkLive(ctx); err != nil {
		return nil, err
	}
	log("✓ UEFI NixOS live environment detected")
	install, err := exec.LookPath("nixos-install")
	if err != nil {
		return nil, fmt.Errorf("nixos-install is required on the live ISO")
	}
	if err := exec.CommandContext(ctx, "sudo", "-n", "true").Run(); err != nil {
		return nil, fmt.Errorf("passwordless sudo is required in the live session")
	}
	key, err := readKey(agePath)
	if err != nil {
		return nil, err
	}

	log("→ Reading installer settings from the flake")
	var source struct{ StorePath string }
	if err := nixJSON(ctx, &source, "flake", "prefetch", "--json", repo); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(source.StorePath, "/nix/store/") {
		return nil, fmt.Errorf("could not resolve an immutable flake snapshot")
	}
	ref := "path:" + source.StorePath
	config := ref + "#nixosConfigurations." + host + ".config"
	var cfg hostConfig
	if err := nixJSON(ctx, &cfg, "eval", "--json", "--no-write-lock-file", config, "--apply", `c: {
		root = c.disko.rootMountPoint;
		disks = builtins.mapAttrs (_: d: { inherit (d) device destroy; type = d.content.type; }) c.disko.devices.disk;
		mounts = builtins.mapAttrs (_: f: f.device) c.fileSystems;
		key = c.sops.age.keyFile;
		secret = toString c.sops.defaultSopsFile;
	}`); err != nil {
		return nil, err
	}
	targets, whole, err := installationTargets(host, cfg)
	if err != nil {
		return nil, err
	}
	if err := checkKey(ctx, key, cfg.Secret); err != nil {
		return nil, err
	}
	log("✓ The supplied age key decrypted the host secrets")

	devices, err := inspectDisks(ctx, targets, whole)
	if err != nil {
		return nil, err
	}
	output, name, confirmation := "mount", "disko-mount", "y"
	if whole {
		output, name = "destroyFormatMount", "disko-destroy-format-mount"
		confirmation = "WIPE " + devices[0].Path
	}
	log("→ Building the Disko script without running it")
	path, err := nixOutput(ctx, "build", "--no-link", "--print-out-paths", "--no-write-lock-file", config+".system.build."+output)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(path, "/nix/store/") || strings.ContainsAny(path, "\n\r") {
		return nil, fmt.Errorf("unexpected Disko output path")
	}
	plan := &Plan{
		Confirmation: confirmation,
		snapshot:     ref,
		host:         host,
		whole:        whole,
		targets:      targets,
		devices:      devices,
		mounts:       cfg.Mounts,
		program:      filepath.Join(path, "bin", name),
		install:      install,
		key:          key,
	}
	for _, device := range devices {
		plan.Summary = append(plan.Summary, strings.TrimSpace(device.Path+" · "+device.Size+" "+device.Model))
	}
	return plan, nil
}

func installationTargets(host string, cfg hostConfig) ([]string, bool, error) {
	if cfg.Root != mountRoot || cfg.Key != keyFile || cfg.Mounts["/"] != "tmpfs" {
		return nil, false, fmt.Errorf("unsupported mount layout or age key destination for %s", host)
	}
	for _, mount := range []string{"/boot", "/home", "/nix", "/persistent", "/swap"} {
		if !strings.HasPrefix(cfg.Mounts[mount], "/dev/") {
			return nil, false, fmt.Errorf("missing disk mount %s for %s", mount, host)
		}
	}
	switch host {
	case "chromebook":
		disk := cfg.Disks["main"]
		if len(cfg.Disks) == 1 && disk.Type == "gpt" && disk.Destroy && disk.Device == "/dev/mmcblk0" {
			return []string{disk.Device}, true, nil
		}
	case "mini-pc":
		boot := diskConfig{Device: "/dev/disk/by-label/NIXOS_BOOT", Type: "filesystem"}
		root := diskConfig{Device: "/dev/disk/by-label/NIXOS_ROOT", Type: "btrfs"}
		if len(cfg.Disks) == 2 && cfg.Disks["boot"] == boot && cfg.Disks["root"] == root {
			return []string{boot.Device, root.Device}, false, nil
		}
	}
	return nil, false, fmt.Errorf("Disko configuration does not match the supported disk policy for %s", host)
}

func (p *Plan) Mount(ctx context.Context, confirmation string, log func(string)) (bool, error) {
	if p.Confirmation == "" || confirmation != p.Confirmation || p.mounted {
		return false, fmt.Errorf("the inspected disk plan was not confirmed")
	}
	devices, err := inspectDisks(ctx, p.targets, p.whole)
	if err != nil {
		return false, err
	}
	if !slices.Equal(devices, p.devices) {
		return false, fmt.Errorf("the target devices changed after confirmation")
	}
	args := []string{"-n", "--", p.program}
	if p.whole {
		log("→ Disko: erasing, partitioning and mounting the confirmed disk")
		args = append(args, "--yes-wipe-all-disks")
	} else {
		log("→ Disko: mounting the existing NixOS filesystems only")
	}
	if err := stream(exec.CommandContext(ctx, "sudo", args...), log); err != nil {
		return false, err
	}
	if err := verifyTargetMounts(ctx, p.mounts); err != nil {
		return false, err
	}
	log("✓ Target mounts verified under /mnt")
	different, err := p.hasDifferentKey(ctx)
	p.mounted = err == nil
	return different, err
}

func (p *Plan) Install(ctx context.Context, replaceKey bool, log func(string)) error {
	if !p.mounted {
		return fmt.Errorf("install target mounts have not been verified")
	}
	if err := verifyTargetMounts(ctx, p.mounts); err != nil {
		return err
	}
	if err := p.copyKey(ctx, replaceKey); err != nil {
		return err
	}
	log("✓ Supplied age key installed with permissions 0600")
	log("→ nixos-install --no-root-password")
	return stream(exec.CommandContext(ctx, "sudo", "-n", "--", p.install,
		"--root", mountRoot, "--no-root-password", "--flake", p.snapshot+"#"+p.host,
		"--no-write-lock-file", "--option", "extra-experimental-features", "nix-command flakes pipe-operators",
		"--option", "accept-flake-config", "true"), log)
}

func nixOutput(ctx context.Context, args ...string) (string, error) {
	args = append([]string{"--extra-experimental-features", "nix-command flakes pipe-operators", "--accept-flake-config"}, args...)
	out, err := exec.CommandContext(ctx, "nix", args...).Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			return "", fmt.Errorf("nix %s: %s", args[3], strings.TrimSpace(string(exit.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func nixJSON(ctx context.Context, into any, args ...string) error {
	out, err := nixOutput(ctx, args...)
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(out), into)
}

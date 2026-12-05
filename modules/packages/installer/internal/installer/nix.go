package installer

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// A flakeHost ties evaluation, the Disko build, and nixos-install to one snapshot.
type flakeHost struct {
	snapshot string
	name     string
}

func (h flakeHost) configRef() string {
	return h.snapshot + "#nixosConfigurations." + h.name + ".config"
}

func (h flakeHost) config(ctx context.Context) (hostConfig, error) {
	var cfg hostConfig
	err := nixJSON(ctx, &cfg, "eval", "--json", "--no-write-lock-file", h.configRef(), "--apply",
		`c: (`+diskLayout+`) c // { secret = toString c.sops.defaultSopsFile; }`)
	return cfg, err
}

func (h flakeHost) buildDisko(ctx context.Context, mode Mode) (string, error) {
	output, name := "formatMount", "disko-format-mount"
	if mode == WholeDisk {
		output, name = "destroyFormatMount", "disko-destroy-format-mount"
	}
	path, err := nixOutput(ctx, "build", "--no-link", "--print-out-paths", "--no-write-lock-file", h.configRef()+".system.build."+output)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(path, "/nix/store/") || strings.ContainsAny(path, "\n\r") {
		return "", fmt.Errorf("unexpected Disko output path")
	}
	return filepath.Join(path, "bin", name), nil
}

func (h flakeHost) install(ctx context.Context, program string, log func(string)) error {
	log("→ nixos-install --no-root-password")
	return stream(exec.CommandContext(ctx, "sudo", "-n", "--", program,
		"--root", mountRoot, "--no-root-password", "--flake", h.snapshot+"#"+h.name,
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

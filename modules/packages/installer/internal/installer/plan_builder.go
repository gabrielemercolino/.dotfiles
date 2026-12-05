package installer

import (
	"context"
	"fmt"
	"os/exec"
)

// planBuilder prepares a plan without mounting or changing disks. The first
// error stops the chain and is returned by its final step.
type planBuilder struct {
	ctx            context.Context
	log            func(string)
	profile        Profile
	host           flakeHost
	installProgram string
	key            ageKey
	layout         hostConfig
	targets        []diskTarget
	err            error
}

func (b *planBuilder) step(run func() error) *planBuilder {
	if b.err == nil {
		b.err = run()
	}
	return b
}

func (b *planBuilder) checkEnvironment() *planBuilder {
	return b.step(func() error {
		if err := checkLive(b.ctx); err != nil {
			return err
		}
		b.log("✓ UEFI NixOS live environment detected")
		install, err := exec.LookPath("nixos-install")
		if err != nil {
			return fmt.Errorf("nixos-install is required on the live ISO")
		}
		if err := exec.CommandContext(b.ctx, "sudo", "-n", "true").Run(); err != nil {
			return fmt.Errorf("passwordless sudo is required in the live session")
		}
		b.installProgram = install
		return nil
	})
}

func (b *planBuilder) readKey(path string) *planBuilder {
	return b.step(func() error {
		key, err := readKey(path)
		b.key = key
		return err
	})
}

func (b *planBuilder) readLayout() *planBuilder {
	return b.step(func() error {
		b.log("→ Reading installer settings from the flake")
		cfg, err := b.host.config(b.ctx)
		if err != nil {
			return err
		}
		targets, err := cfg.targets(b.profile.Mode)
		if err != nil {
			return fmt.Errorf("host %s: %w", b.profile.Name, err)
		}
		b.layout, b.targets = cfg, targets
		return nil
	})
}

func (b *planBuilder) prepareStorage() (*Plan, error) {
	if b.err != nil {
		return nil, b.err
	}
	if b.installProgram == "" || len(b.key) == 0 || len(b.targets) == 0 {
		return nil, fmt.Errorf("installation plan is incomplete")
	}
	if err := b.key.verify(b.ctx, b.layout.Secret); err != nil {
		return nil, err
	}
	b.log("✓ The supplied age key decrypted the host secrets")
	storage, err := prepareStorage(b.ctx, b.host, b.layout.Mounts, b.profile.Mode, b.targets, b.log)
	if err != nil {
		return nil, err
	}
	return &Plan{
		Confirmation:   b.profile.Confirmation(),
		Summary:        storage.summary(),
		host:           b.host,
		storage:        storage,
		installProgram: b.installProgram,
		key:            b.key,
	}, nil
}

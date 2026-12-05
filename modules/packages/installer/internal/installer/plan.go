package installer

import (
	"context"
	"fmt"
	"slices"
)

const (
	mountRoot = "/mnt"
	keyFile   = "/persistent/sops/age/keys.txt"
)

// Plan binds the two confirmations to a flake snapshot and the inspected storage.
type Plan struct {
	Confirmation string
	Summary      []string

	host           flakeHost
	storage        storagePlan
	installProgram string
	key            ageKey
	mounted        bool
}

func (c *Catalog) Prepare(ctx context.Context, name, agePath string, log func(string)) (*Plan, error) {
	i := slices.IndexFunc(c.Profiles, func(p Profile) bool { return p.Name == name })
	if i < 0 {
		return nil, fmt.Errorf("host %q has no installer profile", name)
	}
	b := planBuilder{
		ctx:     ctx,
		log:     log,
		profile: c.Profiles[i],
		host:    flakeHost{snapshot: c.snapshot, name: name},
	}
	return b.checkEnvironment().
		readKey(agePath).
		readLayout().
		prepareStorage()
}

func (p *Plan) Mount(ctx context.Context, review, confirmation string, log func(string)) (bool, error) {
	if review != ReviewConfirmation || p.Confirmation == "" || confirmation != p.Confirmation || p.mounted {
		return false, fmt.Errorf("both confirmations are required for the inspected disk plan")
	}
	if err := p.storage.mount(ctx, log); err != nil {
		return false, err
	}
	log("✓ Target mounts verified under /mnt")
	different, err := p.key.differsFromDestination(ctx)
	p.mounted = err == nil
	return different, err
}

func (p *Plan) Install(ctx context.Context, replaceKey bool, log func(string)) error {
	if !p.mounted {
		return fmt.Errorf("install target mounts have not been verified")
	}
	if err := p.storage.mounts.verify(ctx); err != nil {
		return err
	}
	if err := p.key.install(ctx, replaceKey); err != nil {
		return err
	}
	log("✓ Supplied age key installed with permissions 0600")
	return p.host.install(ctx, p.installProgram, log)
}

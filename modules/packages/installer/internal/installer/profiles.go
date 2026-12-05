package installer

import (
	"context"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

type Mode string

const (
	WholeDisk  Mode = "disk"
	Partitions Mode = "partitions"

	ReviewConfirmation = "y"
)

type Profile struct {
	Name string
	Mode Mode
}

func (p Profile) Action() string {
	if p.Mode == WholeDisk {
		return "Erase and repartition the listed disks"
	}
	return "Format only the listed partitions; keep the partition table"
}

func (p Profile) Confirmation() string { return "ERASE " + p.Name }

// Catalog uses the same immutable flake for discovery and installation.
type Catalog struct {
	Profiles []Profile
	snapshot string
}

var hostName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*$`)

// Read only the layout here; secrets are evaluated for the selected host later.
const diskLayout = `c: let
	devices = c.disko.devices;
in {
	root = c.disko.rootMountPoint;
	disks = builtins.mapAttrs (_: d: {
		inherit (d) device destroy;
		type = d.content.type or null;
		format = d.content.format or (d.content.type or null);
		contentDevice = d.content.device or null;
	}) devices.disk;
	otherDevices = builtins.any (name:
		name != "disk" && name != "nodev" && builtins.substring 0 1 name != "_" && devices.${name} != {}
	) (builtins.attrNames devices);
	mounts = builtins.mapAttrs (_: f: f.device) c.fileSystems;
	key = c.sops.age.keyFile or null;
}`

func LoadCatalog(ctx context.Context, repo string) (*Catalog, error) {
	var source struct{ StorePath string }
	if err := nixJSON(ctx, &source, "flake", "prefetch", "--json", repo); err != nil {
		return nil, err
	}
	if !strings.HasPrefix(source.StorePath, "/nix/store/") {
		return nil, fmt.Errorf("could not resolve an immutable flake snapshot")
	}
	ref := "path:" + source.StorePath
	var layouts map[string]*hostConfig
	if err := nixJSON(ctx, &layouts, "eval", "--json", "--no-write-lock-file", ref+"#nixosConfigurations", "--apply",
		`builtins.mapAttrs (_: h: if h.config ? disko then (`+diskLayout+`) h.config else null)`); err != nil {
		return nil, err
	}
	catalog := &Catalog{snapshot: ref, Profiles: discoverProfiles(layouts)}
	if len(catalog.Profiles) == 0 {
		return nil, fmt.Errorf("no hosts have a supported Disko layout")
	}
	return catalog, nil
}

func discoverProfiles(layouts map[string]*hostConfig) []Profile {
	var profiles []Profile
	for _, name := range slices.Sorted(maps.Keys(layouts)) {
		cfg := layouts[name]
		if cfg == nil || !hostName.MatchString(name) {
			continue
		}
		mode := cfg.mode()
		if _, err := cfg.targets(mode); err == nil {
			profiles = append(profiles, Profile{Name: name, Mode: mode})
		}
	}
	return profiles
}

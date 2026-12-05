package main

type host struct {
	name, target, action, confirm string
	destructive                   bool
}

var hosts = []host{
	{
		name:        "chromebook",
		target:      "/dev/mmcblk0",
		action:      "Erase and repartition the disk",
		confirm:     "WIPE /dev/mmcblk0",
		destructive: true,
	},
	{
		name:    "mini-pc",
		target:  "NIXOS_ROOT and NIXOS_BOOT",
		action:  "Reuse the filesystems without formatting",
		confirm: "y",
	},
}

# Dotfiles

These are my dotfiles for NixOS

## Installation

For clean installations, boot a NixOS live ISO in UEFI mode and run
`./install.sh` from the checkout. Have the host's age key file available.

- **Chromebook:** erases and repartitions its eMMC.
- **Mini-PC:** reformats only `NIXOS_ROOT` and `NIXOS_BOOT`, erasing `/home`
  and `/persistent` too. The partition table, Windows and its separate EFI
  partition are untouched. `NIXOS_BOOT` must not be a shared EFI partition.

Use `./install.sh --test` to simulate both confirmation steps without accessing the key or disks.

To apply this configuration to an existing NixOS installation manually:

```sh
sudo nixos-rebuild switch --flake .#mini-pc
```

## Special thanks

Big thanks to [Nyramu](https://github.com/Nyramu/) for helping and improving the config (check [his dotfiles](https://github.com/Nyramu/.dotfiles/))

## Credits

- [librephoenix](https://github.com/librephoenix/nixos-config)
- [sameeul-haque](https://github.com/sameemul-haque/dotfiles)
- [brunoanesio](https://github.com/brunoanesio/waybar-config)
- [woioeow](https://github.com/woioeow/hyprland-dotfiles)
- [Zaney](https://gitlab.com/Zaney/zaneyos)
- [GaetanLepage](https://github.com/GaetanLepage/nix-config)
- [xaranx64](https://github.com/karanx64/haishi/tree/main)
- [fufexan](https://github.com/fufexan/dotfiles)

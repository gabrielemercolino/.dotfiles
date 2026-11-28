# Clean-install layout: GPT with a single ESP and one btrfs partition holding
# the subvolumes that must survive a reboot. `/` is tmpfs, declared in
# _hardware-configuration.nix.
#
# Wipes the disk. From an installer:
#
#   nix run github:nix-community/disko -- --mode disko --flake .#chromebook
#
# Requires an UEFI payload (MrChromebox); systemd-boot comes from core/boot.nix.
{
  inputs,
  ...
}:
{
  # hosts.<name>.nixos is a deferredModule: this merges into the host's own
  # definition instead of being imported by path, like hosts/home-server/hermes.nix
  hosts.chromebook.nixos = {
    imports = [ inputs.disko.nixosModules.disko ];

    # disko generates these mounts but has no neededForBoot option for btrfs
    # subvolumes: the state volumes must be there before activation runs
    fileSystems."/nix".neededForBoot = true;
    fileSystems."/persistent".neededForBoot = true;
    fileSystems."/.swapvol".neededForBoot = true;

    disko.devices.disk.main = {
      type = "disk";
      # eMMC on most chromebooks: check `lsblk` and change it for SD/USB targets
      device = "/dev/mmcblk0";
      content = {
        type = "gpt";
        partitions = {
          ESP = {
            priority = 1;
            name = "ESP";
            size = "512M";
            type = "EF00";
            content = {
              type = "filesystem";
              format = "vfat";
              extraArgs = [
                "-n"
                "NIXOS_BOOT"
              ];
              mountpoint = "/boot";
              mountOptions = [
                "fmask=0077"
                "dmask=0077"
              ];
            };
          };

          root = {
            priority = 2;
            name = "root";
            size = "100%";
            content = {
              type = "btrfs";
              extraArgs = [
                "-f"
                "-L"
                "NIXOS_ROOT"
              ];
              subvolumes = {
                "@nix" = {
                  mountpoint = "/nix";
                  mountOptions = [ "noatime" ];
                };
                "@home" = {
                  mountpoint = "/home";
                  mountOptions = [ "noatime" ];
                };
                "@persistent" = {
                  mountpoint = "/persistent";
                  mountOptions = [ "noatime" ];
                };
                # `btrfs filesystem mkswapfile` sets NOCOW on the file itself,
                # but the whole subvolume should never COW: nothing else lives here
                "@swap" = {
                  mountpoint = "/.swapvol";
                  mountOptions = [
                    "noatime"
                    "nodatacow"
                  ];
                  swap.swapfile.size = "4G";
                };
              };
            };
          };
        };
      };
    };
  };
}

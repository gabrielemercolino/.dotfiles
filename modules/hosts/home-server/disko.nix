{ inputs, ... }:
{
  hosts.home-server.nixos = {
    imports = [ inputs.disko.nixosModules.disko ];

    fileSystems."/nix".neededForBoot = true;
    fileSystems."/persistent".neededForBoot = true;

    disko.devices = {
      nodev."/" = {
        fsType = "tmpfs";
        mountOptions = [
          "size=25%"
          "mode=755"
        ];
      };

      disk = {
        boot = {
          type = "disk";
          device = "/dev/disk/by-label/boot";
          destroy = false;
          content = {
            type = "filesystem";
            format = "vfat";
            mountpoint = "/boot";
            mountOptions = [
              "fmask=0022"
              "dmask=0022"
            ];
          };
        };

        root = {
          type = "disk";
          device = "/dev/disk/by-label/nixos";
          destroy = false;
          content = {
            type = "btrfs";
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
              "@swap" = {
                mountpoint = "/swap";
                mountOptions = [ "noatime" ];
                swap.swapfile.size = "4G";
              };
            };
          };
        };
      };
    };
  };
}

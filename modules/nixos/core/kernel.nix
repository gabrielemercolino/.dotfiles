{
  self,
  inputs,
  lib,
  ...
}:
{
  flake.modules.nixos = {
    core.imports = [ self.modules.nixos.kernel ];

    kernel =
      { pkgs, ... }:
      {
        config = {
          # cachyos kernel stuff
          nixpkgs.overlays = [ inputs.nix-cachyos-kernel.overlays.pinned ];

          boot.kernelPackages = lib.mkDefault pkgs.cachyosKernels.linuxPackages-cachyos-latest-lto;
          # boot.kernelPackages = mkDefault pkgs.linuxPackages_latest;
        };
      };
  };
}

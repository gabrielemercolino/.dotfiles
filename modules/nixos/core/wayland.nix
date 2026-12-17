{ self, lib, ... }:
{
  flake.modules.nixos = {
    core.imports = [ self.modules.nixos.wayland ];

    wayland =
      { pkgs, host, ... }:
      {
        config = lib.mkIf (!host.headless) {
          services.xserver.enable = lib.mkDefault true;

          # needed for gpu-screen-recorder in a wayland context
          security.wrappers.gsr-kms-server = {
            owner = "root";
            group = "root";
            capabilities = "cap_sys_admin+ep";
            source = "${pkgs.gpu-screen-recorder}/bin/gsr-kms-server";
            setuid = false;
            setgid = false;
          };
        };
      };
  };
}

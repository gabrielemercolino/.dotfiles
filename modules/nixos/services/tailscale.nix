{ self, lib, ... }:
{
  flake.modules.nixos = {
    services.imports = [ self.modules.nixos.tailscale ];

    tailscale =
      { config, ... }:
      let
        cfg = config.gab.services.tailscale;
      in
      {
        options.gab.services.tailscale = {
          enable = lib.mkEnableOption "tailscale";
        };

        config = lib.mkIf cfg.enable {
          preservation.preserveAt."/persistent".directories = [ "/var/lib/tailscale" ];

          services.tailscale.enable = true;
        };
      };
  };
}

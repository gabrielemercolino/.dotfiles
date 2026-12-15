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

          openFirewall = lib.mkOption {
            type = lib.types.bool;
            default = false;
            description = "Open the Tailscale UDP port in the firewall.";
          };

          useRoutingFeatures = lib.mkOption {
            type = lib.types.enum [
              "none"
              "client"
              "server"
              "both"
            ];
            default = "none";
            description = "Tailscale routing features (subnet routers, exit nodes).";
          };
        };

        config = lib.mkIf cfg.enable {
          preservation.preserveAt."/persistent".directories = [ "/var/lib/tailscale" ];

          services.tailscale = {
            enable = true;
            inherit (cfg) openFirewall useRoutingFeatures;
          };
        };
      };
  };
}

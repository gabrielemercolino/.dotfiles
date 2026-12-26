{
  self,
  inputs,
  lib,
  ...
}:
{
  flake.modules.nixos = {
    services.imports = [ self.modules.nixos.paseo ];

    paseo =
      {
        config,
        pkgs,
        user,
        ...
      }:
      let
        cfg = config.gab.services.paseo;
      in
      {
        imports = [ inputs.paseo.nixosModules.paseo ];

        options.gab.services.paseo = {
          enable = lib.mkEnableOption "Paseo daemon (web GUI + remote access for coding agents)";

          port = lib.mkOption {
            type = lib.types.port;
            default = 6767;
            description = "Port the Paseo daemon listens on.";
          };
        };

        config = lib.mkIf cfg.enable {
          services.paseo = {
            enable = true;

            package = pkgs.paseo;

            inherit (cfg) port;
            user = user.name;
            openFirewall = true;

            # bound to localhost; remote clients use the relay or Tailscale
            listenAddress = "127.0.0.1";

            environment = {
              PASEO_WEB_UI_ENABLED = "true";
              PASEO_RELAY_ENABLED = "true";
              # otherwise pi falls back to ~/.pi/agent (empty) and reports no API key
              PI_CODING_AGENT_DIR = "/home/${user.name}/.config/pi/agent";
            };
          };
        };
      };
  };
}

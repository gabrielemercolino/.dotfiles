{ lib, ... }:
{
  flake.modules.homeManager = {
    pi =
      { config, pkgs, ... }:
      let
        cfg = config.gab.cli.pi;
      in
      {
        config = lib.mkIf cfg.enable {
          programs.pi-coding-agent.extraPackages = [ pkgs.python3 ];
          xdg.configFile = {
            "pi/agent/extensions/diagrams/index.js".source = ./index.js;
            "pi/agent/extensions/diagrams/server.mjs".source = ./server.mjs;
          };
        };
      };
  };
}

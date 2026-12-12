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
          programs.pi-coding-agent.extraPackages = [ pkgs.librsvg ];

          xdg.configFile."pi/agent/extensions/svg-guard/index.js".source = ./index.js;
        };
      };
  };
}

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
          programs.pi-coding-agent.extraPackages = [ pkgs.rtk ];

          # Stock RTK Pi extension: rewrites bash commands to `rtk <cmd>`.
          xdg.configFile."pi/agent/extensions/rtk.ts".source = "${pkgs.rtk.src}/hooks/pi/rtk.ts";
        };
      };
  };
}

{ lib, ... }:
{
  flake.modules.homeManager = {
    pi =
      { config, ... }:
      let
        cfg = config.gab.cli.pi;
      in
      {
        config = lib.mkIf cfg.enable {
          xdg.configFile."pi/agent/extensions/artifact-paths/index.js".source = ./index.js;
        };
      };
  };
}

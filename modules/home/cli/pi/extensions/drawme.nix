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
          programs.pi-coding-agent = {
            extraPackages = with pkgs; [
              nodejs
              drawio
              xvfb-run
            ];

            settings.packages = [ "npm:@senad-d/drawme" ];
          };
        };
      };
  };
}

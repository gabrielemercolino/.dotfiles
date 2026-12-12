{ lib, ... }:
{
  flake.modules.homeManager = {
    pi =
      { config, pkgs, ... }:
      let
        cfg = config.gab.cli.pi;

        python = pkgs.python3.withPackages (
          ps: with ps; [
            matplotlib
            numpy
            pandas
            scipy
            seaborn
          ]
        );
      in
      {
        config = lib.mkIf (cfg.enable && cfg.remote.enable) {
          # Generated charts, exports and reports belong in /tmp
          home.sessionVariables.PI_DATA_AGENT_ALLOWED_PATHS = "/tmp";

          programs.pi-coding-agent = {
            extraPackages =
              with pkgs;
              [
                nodejs
                drawio
                xvfb-run
              ]
              ++ [ python ];

            settings.packages = [
              "npm:pi-data-agent-extension"
              "npm:@senad-d/drawme"
            ];
          };
        };
      };
  };
}

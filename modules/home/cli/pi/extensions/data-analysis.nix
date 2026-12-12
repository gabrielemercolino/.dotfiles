{ lib, ... }:
{
  flake.modules.homeManager = {
    pi =
      { config, pkgs, ... }:
      let
        cfg = config.gab.cli.pi;

        pythonEnv = pkgs.python3.withPackages (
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
        config = lib.mkIf cfg.enable {
          # The agent's path checker only accepts /tmp, where artifact-paths puts
          # charts, exports and reports
          home.sessionVariables.PI_DATA_AGENT_ALLOWED_PATHS = "/tmp";

          programs.pi-coding-agent = {
            extraPackages = with pkgs; [
              nodejs
              drawio
              xvfb-run
              pythonEnv
            ];

            settings.packages = [
              "npm:pi-data-agent-extension"
              "npm:@senad-d/drawme"
            ];
          };
        };
      };
  };
}

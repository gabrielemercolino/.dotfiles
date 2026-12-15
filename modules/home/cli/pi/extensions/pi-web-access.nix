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
            extraPackages = [ pkgs.nodejs ];
            settings = {
              packages = [ "npm:pi-web-access" ];
            };
          };

          xdg.configFile."pi/agent/web-search.json".text = builtins.toJSON {
            provider = "duckduckgo";
            webSearch.allowedProviders = [ "duckduckgo" ];
          };
        };
      };
  };
}

{ lib, ... }:
{
  flake.modules.homeManager = {
    zen =
      { config, user, ... }:
      let
        cfg = config.gab.browsers.zen;
      in
      {
        programs.zen-browser = lib.mkIf cfg.enable {
          profiles.${user.name}.search = {
            force = true;
            default = "ddg";
            order = [
              "ddg"
              "MyNixOS"
            ];

            engines = {
              # `ddg` is the config engine id Zen ships as DuckDuckGo; declaring
              # only metaData keeps it config-provided instead of re-defining it.
              ddg = { };

              MyNixOS = {
                name = "MyNixOS";
                urls = [
                  {
                    template = "https://mynixos.com/search?q={searchTerms}";
                  }
                ];
                icon = "https://mynixos.com/favicon.ico";
                definedAliases = [ "mynix" ];
              };
            };
          };

          policies.SearchEngines = {
            PreventInstalls = true;
          };
        };
      };
  };
}

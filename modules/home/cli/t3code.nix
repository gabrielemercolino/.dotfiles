{ self, lib, ... }:
{
  flake.modules.homeManager = {
    cli.imports = [ self.modules.homeManager.t3code ];

    t3code =
      { config, ... }:
      let
        cfg = config.gab.cli.t3code;
      in
      {
        imports = [ self.modules.homeManager.pi ];

        options.gab.cli.t3code = {
          enable = lib.mkEnableOption "T3 Code";
        };

        config = lib.mkIf cfg.enable {
          gab.cli.pi.enable = lib.mkDefault true;

          programs.t3code = {
            enable = true;
            userSettings = {
              enableProviderUpdateChecks = false;

              providerInstances = {
                pi = {
                  driver = "pi";
                  enabled = true;
                  config = {
                    enabled = true;
                    launchArgs = "--agent-dir ${"${config.xdg.configHome}/pi/agent"}";
                  };
                };
              };
            };
          };
        };
      };
  };
}

{ self, lib, ... }:
{
  flake.modules.nixos = {
    hm.imports = [ self.modules.nixos.t3code-hm ];

    t3code-hm =
      { config, user, ... }:
      let
        cfg = config.home-manager.users.${user.name}.gab.cli.t3code or { enable = false; };
      in
      {
        config = lib.mkIf cfg.enable {
          users.users.${user.name}.linger = true;
        };
      };
  };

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
            # Settings must stay mutable: `t3 serve` rewrites settings.json

            server = {
              enable = true;
              extraArgs = [ "--lan" ];
            };

            userSettings = {
              enableProviderUpdateChecks = false;

              enablePreviewTunnel = false;
              enableDeviceSupport = false;
              enableAgentDeviceAccess = false;
              promptSuggestionsEnabled = false;
              keepAwakeWhileAgentsWork = false;

              storageCleanup = {
                worktreeOnMerge = true;
                worktreeOnDelete = true;
              };

              sourceControlWritingStyle.mode = "conventional_commits";

              providerInstances = {
                pi = {
                  driver = "pi";
                  enabled = true;
                  config = {
                    enabled = true;
                    launchArgs = "--agent-dir ${"${config.xdg.configHome}/pi/agent"}";
                  };
                };
                claudeAgent = {
                  driver = "claudeAgent";
                  enabled = false;
                };
                codex = {
                  driver = "codex";
                  enabled = false;
                };
              };
            };
          };
        };
      };
  };
}

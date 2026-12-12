{ self, lib, ... }:
{
  flake.modules.homeManager = {
    cli.imports = [ self.modules.homeManager.pi ];

    pi =
      { config, ... }:
      let
        cfg = config.gab.cli.pi;
        agentDir = "${config.xdg.configHome}/pi/agent";
      in
      {
        options.gab.cli.pi = {
          enable = lib.mkEnableOption "pi coding agent";

          remote.enable = lib.mkEnableOption "the Hermes-like agent mode";
        };

        config = lib.mkIf cfg.enable {
          programs.pi-coding-agent = {
            enable = true;
            configDir = agentDir;
            settings = {
              defaultProvider = "deepseek";
              defaultModel = "deepseek-flash";
              defaultThinkingLevel = "high";
              markdown.mermaid = "final";
              skills = [ ./skills ];
            };
            appendSystem = ./APPEND_SYSTEM.md;
          };
        };
      };
  };
}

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
        options.gab.cli.pi.enable = lib.mkEnableOption "pi coding agent";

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
              defaultTools = [ "+codemode" ];
            };
            appendSystem = ./APPEND_SYSTEM.md;
          };
        };
      };
  };
}

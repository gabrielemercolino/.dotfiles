{ self, lib, ... }:
{
  flake.modules.homeManager = {
    cli.imports = [ self.modules.homeManager.a0lite ];

    a0lite =
      {
        config,
        host,
        pkgs,
        ...
      }:
      let
        cfg = config.gab.cli.a0lite;
        unwrapped = self.packages.${host.system}.a0lite-unwrapped;

        a0lite = pkgs.stdenvNoCC.mkDerivation {
          pname = "a0lite";
          version = "0.12.0";

          dontUnpack = true;
          nativeBuildInputs = [ pkgs.makeWrapper ];

          installPhase = ''
            runHook preInstall
            mkdir -p $out/bin
            makeWrapper ${pkgs.python3}/bin/python3 $out/bin/a0lite \
              --add-flags ${unwrapped}/share/a0lite/a0lite/__main__.py \
              --set PYTHONPATH ${unwrapped}/share/a0lite/a0lite \
              --set A0LITE_HOME ${config.xdg.configHome}/a0lite \
              --prefix PATH : ${
                pkgs.lib.makeBinPath [
                  pkgs.coreutils
                  pkgs.bashInteractive
                  pkgs.python3
                ]
              }
            ln -s a0lite $out/bin/a0
            runHook postInstall
          '';

          meta = {
            description = "Agent Zero Lite - a terminal agent with zero runtime dependencies";
            homepage = "https://github.com/agent0ai/a0lite";
            license = pkgs.lib.licenses.mit;
            mainProgram = "a0lite";
            platforms = pkgs.lib.platforms.linux;
          };
        };
      in
      {
        options.gab.cli.a0lite = {
          enable = lib.mkEnableOption "a0lite";
        };

        config = lib.mkIf cfg.enable {
          home.packages = [ a0lite ];

          sops.secrets = {
            "deepseek/key" = { };
            "openrouter/key" = { };
          };

          xdg.configFile = {
            "a0lite/config/.a0lite/AGENTS.md".source = ./AGENTS.md;

            "a0lite/config/.a0lite/extensions/memory.py".source = ./extensions/memory.py;

            "a0lite/config/.a0lite/extensions/web.py".source = ./extensions/web.py;

            "a0lite/config/.a0lite/extensions/diagrams.py".source = ./extensions/diagrams.py;

            "a0lite/config/.a0lite/skills/versioning-preferences/SKILL.md".source =
              ../pi/skills/versioning-preferences/SKILL.md;

            "a0lite/config/.a0lite/skills/subagents/SKILL.md".source = ./skills/subagents/SKILL.md;

            "a0lite/config/.a0lite/skills/diagrams/SKILL.md".source = ./skills/diagrams/SKILL.md;

            "a0lite/config/.a0lite/skills/architecture-diagram".source = ../pi/skills/architecture-diagram;
          };

          sops.templates."a0lite-config" = {
            path = "${config.xdg.configHome}/a0lite/config/.a0lite/config.json";
            mode = "0600";
            content = builtins.toJSON {
              provider = "deepseek";
              model = "deepseek-flash";
              context.limit = 200000;
              providers = {
                deepseek = {
                  key = config.sops.placeholder."deepseek/key";
                  models."deepseek-flash".body.reasoning_effort = null;
                };
                openrouter = {
                  key = config.sops.placeholder."openrouter/key";
                  models."google/gemini-4-neon".body.max_tokens = 32768;
                };
              };
            };
          };
        };
      };
  };
}

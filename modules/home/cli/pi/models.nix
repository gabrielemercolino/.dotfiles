{ lib, ... }:
{
  flake.modules.homeManager = {
    pi =
      { config, ... }:
      let
        cfg = config.gab.cli.pi;
      in
      {
        config = lib.mkIf cfg.enable {
          sops.secrets = {
            "deepseek/key" = { };
            "openrouter/key" = { };
          };

          programs.pi-coding-agent.models.providers = {
            deepseek = {
              apiKey = "!cat ${config.sops.secrets."deepseek/key".path}";
              modelOverrides = {
                deepseek-flash.contextWindow = 200000;
                deepseek-v4-pro.contextWindow = 200000;
              };
            };

            openrouter = {
              apiKey = "!cat ${config.sops.secrets."openrouter/key".path}";
              modelOverrides = {
                "google/gemini-4-neon".maxTokens = 32768;
              };
            };
          };
        };
      };
  };
}

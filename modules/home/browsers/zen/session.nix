{ lib, ... }:
{
  flake.modules.homeManager = {
    zen =
      {
        config,
        user,
        ...
      }:
      let
        cfg = config.gab.browsers.zen;
      in
      {
        programs.zen-browser = lib.mkIf cfg.enable {
          profiles.${user.name} = {
            # Nix owns the pinned tabs: anything pinned in the UI is dropped on
            # the next activation. Set to false to keep manual pins instead.
            pinsForce = true;
            pinsForceAction = "remove";
            # Nix owns the spaces too: the random per-host space Zen creates on
            # first run is dropped.
            spacesForce = true;

            # External links open in the current space, not a Little Zen window.
            spaceRouting.defaultExternalRoute = "most-recent-space";

            spaces.main = {
              name = "Space";
              icon = "🌐";
              position = 1000;

              pins.gmail = {
                url = "https://mail.google.com/mail/u/0/#inbox";
                title = "Gmail";
                position = 6;
              };

              pins.whatsapp = {
                url = "https://web.whatsapp.com/";
                title = "WhatsApp";
                position = 7;
              };
            };

            pins = {
              chatgpt = {
                url = "https://chatgpt.com/";
                title = "ChatGPT";
                position = 1;
                isEssential = true;
              };

              claude = {
                url = "https://claude.ai/new";
                title = "Claude";
                position = 2;
                isEssential = true;
              };

              gemini = {
                url = "https://gemini.google.com/app";
                title = "Gemini";
                position = 3;
                isEssential = true;
              };

              deepseek = {
                url = "https://chat.deepseek.com/";
                title = "DeepSeek";
                position = 4;
                isEssential = true;
              };

              paseo = {
                url = "http://localhost:6767/";
                title = "Paseo";
                position = 5;
                isEssential = true;
              };
            };
          };
        };
      };
  };
}

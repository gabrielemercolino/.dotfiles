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

        spaceId = "7b944fb5-73fb-4879-bad6-35f9ad712330";
      in
      {
        programs.zen-browser = lib.mkIf cfg.enable {
          profiles.${user.name} = {
            # Nix owns the pinned tabs: anything pinned in the UI is dropped on
            # the next activation. Set to false to keep manual pins instead.
            pinsForce = true;
            pinsForceAction = "remove";
            # Nix owns the spaces too: the random per-host space Zen creates on
            # first run is dropped, so `id` below is valid on every host.
            spacesForce = true;

            spaces.main = {
              name = "Space";
              id = spaceId;
              icon = "🌐";
              position = 1000;

              pins.gmail = {
                id = "17c05731-cd3c-4d6f-8f34-d8303eeff3d7";
                url = "https://mail.google.com/mail/u/0/#inbox";
                title = "Gmail";
                position = 4;
              };

              pins.discord = {
                id = "5c2a91f8-3d0b-4a6e-9c71-8f2bb45de610";
                url = "https://discord.com/channels/@me";
                title = "Discord";
                position = 5;
              };

              pins.whatsapp = {
                id = "e4f7b0c2-6a51-4d38-b7f9-2ac1d8e5b743";
                url = "https://web.whatsapp.com/";
                title = "WhatsApp";
                position = 6;
              };
            };

            pins = {
              chatgpt = {
                id = "1863ac4c-45a4-4742-8c0a-c2ad6139dc5e";
                url = "https://chatgpt.com/";
                title = "ChatGPT";
                position = 1;
                isEssential = true;
              };

              claude = {
                id = "b9e88b51-8970-4335-85fa-a7d70e7b3916";
                url = "https://claude.ai/new";
                title = "Claude";
                position = 2;
                isEssential = true;
              };

              deepseek = {
                id = "438c023a-3a65-4bf6-bb01-6d49239d2b3d";
                url = "https://chat.deepseek.com/";
                title = "DeepSeek";
                position = 3;
                isEssential = true;
              };
            };
          };
        };
      };
  };
}

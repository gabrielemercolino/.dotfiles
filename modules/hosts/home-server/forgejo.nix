{ ... }:
{
  hosts.home-server = {
    nixos =
      {
        config,
        pkgs,
        user,
        ...
      }:
      {
        gab.dashboard.cards.forgejo = {
          title = "Forgejo";
          icon = "⑂";
          color = "olive";
          order = 30;
          description = "Repository Git";
          url = config.services.forgejo.settings.server.ROOT_URL;
        };

        services = {
          forgejo = {
            enable = true;
            stateDir = "/tank/forgejo";
            settings = {
              "git.timeout" = {
                MIGRATE = 60 * 30; # seconds
                CLONE = 60 * 30;
              };
              server = {
                DOMAIN = "forgejo.ciruzzo.win";
                ROOT_URL = "https://forgejo.ciruzzo.win/";
                HTTP_ADDR = "127.0.0.1";
                SSH_DOMAIN = "git.ciruzzo.win";
              };
            };
          };
        };

        systemd.services = {
          forgejo = {
            after = [ "zfs-mount.service" ];
            requires = [ "zfs-mount.service" ];
          };
        };
      };
  };
}

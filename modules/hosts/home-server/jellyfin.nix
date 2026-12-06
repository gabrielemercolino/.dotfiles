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
        gab.dashboard.cards.jellyfin = {
          title = "Jellyfin";
          icon = "△";
          color = "orange";
          order = 20;
          description = "Streaming";
          url = "https://jellyfin.ciruzzo.win";
          widget = "jellyfin";
        };

        sops.secrets."homepage/jellyfin/key" = { };
        systemd.services.home-dashboard.serviceConfig.LoadCredential = [
          "jellyfin-key:${config.sops.secrets."homepage/jellyfin/key".path}"
        ];

        systemd.tmpfiles.rules = [ "d /tank/jellyfin 0755 ${user.name} users -" ];

        services = {
          jellyfin = {
            enable = true;
            dataDir = "/tank/jellyfin";
            user = user.name;
            openFirewall = true;
          };
        };

        systemd.services = {
          jellyfin = {
            after = [ "zfs-mount.service" ];
            requires = [ "zfs-mount.service" ];
          };
        };
      };
  };
}

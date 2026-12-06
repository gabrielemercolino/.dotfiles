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
        gab.dashboard.cards.duplicati = {
          title = "Duplicati";
          icon = "▣";
          color = "orange";
          order = 60;
          description = "Backup automatici";
          detailFile = "/run/dashboard-backup/status";
          url = "https://duplicati.ciruzzo.win";
        };

        systemd.tmpfiles.rules = [ "d /tank/duplicati 0700 ${user.name} duplicati -" ];

        sops = {
          secrets = {
            "duplicati/db/key" = { };
            "duplicati/web/key" = { };
          };
          templates."duplicati.env".content = ''
            SETTINGS_ENCRYPTION_KEY=${config.sops.placeholder."duplicati/db/key"}
            DUPLICATI__WEBSERVICE_PASSWORD=${config.sops.placeholder."duplicati/web/key"}
          '';
        };

        services = {
          duplicati = {
            enable = true;
            interface = "any";
            user = user.name;
            dataDir = "/tank/duplicati";
            parameters = "--webservice-allowedhostnames=*";
          };
        };

        systemd.services = {
          duplicati = {
            unitConfig.RequiresMountsFor = "/tank/duplicati";
            serviceConfig.EnvironmentFile = config.sops.templates."duplicati.env".path;
          };
        };

        # Export only the last outcome. The dashboard cannot read the backup database.
        systemd.services.dashboard-backup-status = {
          startAt = "*-*-* *:*:00";
          after = [ "duplicati.service" ];
          serviceConfig = {
            Type = "oneshot";
            User = config.services.duplicati.user;
            RuntimeDirectory = "dashboard-backup";
            RuntimeDirectoryPreserve = "yes";
            ProtectSystem = "strict";
            ProtectHome = true;
            NoNewPrivileges = true;
          };
          script = ''
            ${pkgs.python3}/bin/python ${./_dashboard/backup-status.py} \
              "${config.services.duplicati.dataDir}/Duplicati-server.sqlite" /run/dashboard-backup/status
          '';
        };

        networking.firewall.interfaces.tailscale0.allowedTCPPorts = [ 8200 ];
      };
  };
}

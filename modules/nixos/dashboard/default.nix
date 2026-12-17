{ ... }:
{
  flake.modules.nixos.dashboard =
    {
      config,
      lib,
      pkgs,
      ...
    }:
    let
      inherit (lib) mkOption types;
      cfg = config.gab.dashboard;
      field = type: default: mkOption { inherit type default; };
      card = types.submodule {
        options = {
          title = mkOption { type = types.str; };
          description = field types.str "";
          detailFile = field (types.nullOr types.str) null;
          icon = field types.str "›";
          order = field types.int 100;
          url = field (types.nullOr (types.strMatching "https?://.+")) null;
          widget = field (types.enum [
            "link"
            "minecraft"
            "jellyfin"
          ]) "link";
          copyAddress = field (types.nullOr types.str) null;
        };
      };
      python = pkgs.python3.withPackages (p: [
        p.flask
        p.waitress
        p.psutil
        p.mcstatus
      ]);
      settings = pkgs.writeText "dashboard.json" (
        builtins.toJSON {
          inherit (cfg) hostname port;
          pool = cfg.zfsPool;
          cards = lib.sort (a: b: a.order < b.order) (
            lib.mapAttrsToList (id: value: value // { inherit id; }) cfg.cards
          );
        }
      );
    in
    {
      options.gab.dashboard = {
        hostname = mkOption { type = types.str; };
        port = field types.port 8082;
        zfsPool = field types.str "tank";
        cards = field (types.attrsOf card) { };
      };

      config = {
        users.groups.home-dashboard = { };
        users.users.home-dashboard = {
          isSystemUser = true;
          group = "home-dashboard";
        };

        security.polkit.enable = true;
        security.polkit.extraConfig = ''
          polkit.addRule(function(action, subject) {
            if (subject.user === "home-dashboard" &&
                (action.id === "org.freedesktop.login1.reboot" ||
                 action.id === "org.freedesktop.login1.reboot-multiple-sessions"))
              return polkit.Result.YES;
          });
        '';

        systemd.services.home-dashboard = {
          description = "Home server dashboard";
          wantedBy = [ "multi-user.target" ];
          after = [ "sops-install-secrets.service" ];
          path = [
            pkgs.systemd
            config.boot.zfs.package
          ];
          environment = {
            DASHBOARD_CONFIG = settings;
            LC_ALL = "C";
          };
          serviceConfig = {
            User = "home-dashboard";
            ExecStart = "${python}/bin/python ${./.}/server.py";
            Restart = "on-failure";
            NoNewPrivileges = true;
            ProtectSystem = "strict";
            ProtectHome = true;
            PrivateTmp = true;
          };
        };
      };
    };
}

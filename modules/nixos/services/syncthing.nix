{ self, lib, ... }:
{
  flake.modules.nixos = {
    services.imports = [ self.modules.nixos.syncthing ];

    syncthing =
      {
        config,
        host,
        user,
        ...
      }:
      let
        cfg = config.gab.services.syncthing;

        devices =
          {
            mini-pc = "3NFKWXU-VJJUNFA-AZKSNNK-I2UTYRF-6N2W5HE-4CB3P2C-RKC4QPM-M73TYAU";
            chromebook = "BTDDZCY-HCEG44H-OXNRWNP-4ULQTFV-NAEHYB6-LASKH6Y-PJDYCBE-3VCZWAN";
            realme-gt-me = "LPO6JQZ-EAIUQ66-4A6QJXA-KSXDV4O-ZZPB7HJ-YLW3XSI-UWLD37I-U2XGFQ2";
          }
          |> lib.filterAttrs (name: _: name != host.name);
      in
      {
        options.gab.services.syncthing = {
          enable = lib.mkEnableOption "syncthing";
        };

        config = lib.mkIf cfg.enable {
          sops.secrets."syncthing/gui-password".owner = user.name;

          services.syncthing = {
            enable = true;
            user = user.name;
            dataDir = "/home/${user.name}";
            configDir = "/home/${user.name}/.config/syncthing";
            openDefaultPorts = true;
            overrideDevices = true;
            overrideFolders = true;

            guiPasswordFile = config.sops.secrets."syncthing/gui-password".path;

            settings = {
              gui.user = user.name;
              devices = devices |> lib.mapAttrs (_: id: { inherit id; });
              folders.syncthing = {
                path = "/home/${user.name}/Syncthing";
                devices = lib.attrNames devices;
              };
            };
          };
        };
      };
  };
}

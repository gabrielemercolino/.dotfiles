{
  self,
  inputs,
  lib,
  ...
}:
let
  inherit (lib)
    mkOption
    optional
    types
    ;

  pathList = mkOption {
    type = types.listOf (types.either types.str (types.attrsOf types.anything));
    default = [ ];
    description = ''
      Paths (or preservation attrsets like { directory = "..."; inInitrd = true; })
      to keep across reboots.
    '';
  };
in
{
  flake.modules.nixos = {
    core.imports = [ self.modules.nixos.preservation ];

    preservation =
      { config, ... }:
      let
        cfg = config.gab.preservation;

        # state every NixOS install needs to keep its identity across boots
        baseDirectories = [
          {
            directory = "/var/lib/nixos";
            inInitrd = true;
          }
          # /tmp on disk, not in RAM.
          {
            directory = "/tmp";
            mode = "1777";
          }
        ]
        ++ optional (!(config.fileSystems ? "/var/log")) "/var/log/journal";

        baseFiles = [
          {
            file = "/etc/machine-id";
            inInitrd = true;
          }
        ];
      in
      {
        imports = [ inputs.preservation.nixosModules.default ];

        options.gab.preservation = {
          directories = pathList;
          files = pathList;
        };

        config = {
          boot.tmp.cleanOnBoot = true;

          # a journal that grows without bound is the only state this setup
          # accumulates on its own
          services.journald.settings.Journal.SystemMaxUse = "1G";

          # /etc/machine-id is bind-mounted from the persistent volume, so the
          # unit that saves an initrd-generated transient id has nothing to do
          # and fails ("/etc/machine-id is not on a temporary file system"),
          # leaving systemd degraded on every boot
          systemd.suppressedSystemUnits = [ "systemd-machine-id-commit.service" ];

          preservation = {
            enable = true;

            preserveAt."/persistent" = {
              directories = baseDirectories ++ cfg.directories;
              files = baseFiles ++ cfg.files;
            };
          };
        };
      };
  };
}

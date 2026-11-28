{ self, inputs, lib, ... }:
let
  inherit (lib)
    mkIf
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
      { config, user, ... }:
      let
        cfg = config.gab.preservation;

        # state every NixOS install needs to keep its identity across boots
        baseDirectories =
          [
            {
              directory = "/var/lib/nixos";
              inInitrd = true;
            }
            # /tmp on disk, not in RAM.
            {
              directory = "/tmp";
              mode = "1777";
            }
            # without it a boot that fails before the shutdown writes nothing;
            # hosts that already keep /var/log on its own subvolume don't need it
            "/etc/ssh"
            "/etc/NetworkManager/system-connections"
            "/var/lib/NetworkManager"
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

        # Declaring a /persistent mount is the opt-in: the module never touches
        # fileSystems itself, so this test cannot recurse. Hosts without that
        # volume get the import and nothing else.
        config = mkIf (config.fileSystems ? "/persistent") {
          assertions = [
            {
              assertion = !(config.sops.useSystemdActivation or false);
              message = ''
                gab.preservation feeds the password to users through a sops
                neededForUsers secret, which sops-nix only supports on the
                activation-script path: remove sops.useSystemdActivation on
                this host.
              '';
            }
          ];

          boot.tmp.cleanOnBoot = true;

          # a journal that grows without bound is the only state this setup
          # accumulates on its own
          services.journald.settings.Journal.SystemMaxUse = "1G";

          # /etc/shadow starts empty on every boot, so the hash cannot live in
          # mutable state. sops installs neededForUsers secrets during
          # activation, before users are created; mutableUsers=false makes it
          # rewrite the entry instead of keeping the stale one.
          users.mutableUsers = false;
          users.users.${user.name}.hashedPasswordFile = config.sops.secrets."user/password".path;
          sops.secrets."user/password".neededForUsers = true;

          # activation only sees /, /nix and /persistent: a key in /home is too
          # late. hosts override the same path for home-manager and the CLI.
          sops.age.keyFile = "/persistent/sops/age/keys.txt";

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

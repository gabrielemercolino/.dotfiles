{ self, lib, ... }:
{
  flake.modules.nixos = {
    apps.imports = [ self.modules.nixos.wireshark ];

    wireshark =
      {
        config,
        pkgs,
        user,
        ...
      }:
      let
        cfg = config.gab.apps.wireshark;
      in
      {
        options.gab.apps.wireshark = {
          enable = lib.mkEnableOption "wireshark";
        };

        config = lib.mkIf cfg.enable {
          users.users.${user.name}.extraGroups = [ "wireshark" ];

          programs.wireshark = {
            enable = true;
            package = pkgs.wireshark;
          };
        };
      };
  };
}

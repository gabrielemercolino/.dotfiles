{ self, lib, ... }:
{
  flake.modules.nixos = {
    apps.imports = [ self.modules.nixos.localsend ];

    localsend =
      { config, host, ... }:
      let
        cfg = config.gab.apps.localsend;
      in
      {
        options.gab.apps.localsend = {
          enable = lib.mkEnableOption "localsend";
        };

        config = lib.mkIf cfg.enable {
          programs.localsend = {
            enable = true;
            package = self.packages.${host.system}.localsend;
          };
        };
      };
  };
}

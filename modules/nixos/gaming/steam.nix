{
  self,
  inputs,
  lib,
  ...
}:
{
  flake.modules.nixos = {
    gaming.imports = [ self.modules.nixos.steam ];

    steam =
      {
        config,
        pkgs,
        user,
        ...
      }:
      let
        cfg = config.gab.gaming.steam;

        games = {
          "230410" = "Warframe";
          "504210" = "SHENZHEN I/O";
          "1229490" = "ULTRAKILL";
          "2464530" = "VOIN";
        };

        gameDefaults = {
          env.LD_PRELOAD = "";
          language = "italian";
          updateBehavior = "always";
          wrappers = with pkgs; [
            gamemode
            mangohud
          ];
        };
      in
      {
        imports = [ inputs.steam-config-nix.nixosModules.default ];

        options.gab.gaming.steam = {
          enable = lib.mkEnableOption "steam";
        };

        config = lib.mkIf cfg.enable {
          boot.kernelModules = [ "ntsync" ];

          # needed to make the renice setting work
          users.users.${user.name}.extraGroups = [ "gamemode" ];

          programs = {
            gamemode = {
              enable = true;
              enableRenice = true;
              settings = {
                general = {
                  renice = 5;
                  igpu_desiredgov = "performance";
                };
              };
            };

            steam = {
              enable = true;
              extraCompatPackages = [ pkgs.proton-ge-bin ];
              extest.enable = false; # ain't compiling allat

              config = {
                enable = true;
                defaultCompatTool = pkgs.proton-ge-bin;
                displayRatesAsBits = false;
                apps = games |> lib.mapAttrs (_: name: gameDefaults // { inherit name; });
              };
            };
          };
        };
      };
  };
}

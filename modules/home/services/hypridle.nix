{ self, lib, ... }:
{
  flake.modules.homeManager = {
    services.imports = [ self.modules.homeManager.hypridle ];

    hypridle =
      { config, ... }:
      let
        cfg = config.gab.services.hypridle;

        dpmsOff = "hyprctl dispatch 'hl.dsp.dpms({ action = \"disable\" })'";
        dpmsOn = "hyprctl dispatch 'hl.dsp.dpms({ action = \"enable\" })'";
      in
      {
        options.gab.services.hypridle = {
          enable = lib.mkEnableOption "hypridle";
        };

        config = lib.mkIf cfg.enable {
          services.hypridle = {
            enable = true;
            settings = {
              general = {
                lock_cmd = "pidof hyprlock || hyprlock";
                before_sleep_cmd = "loginctl lock-session";
                after_sleep_cmd = dpmsOn;
              };

              listener = [
                {
                  timeout = 5 * 60;
                  on-timeout = "loginctl lock-session";
                }
                {
                  timeout = 10 * 60;
                  on-timeout = dpmsOff;
                  on-resume = dpmsOn;
                }
                {
                  timeout = 30 * 60;
                  on-timeout = "systemctl suspend";
                }
              ];
            };
          };
        };
      };
  };
}

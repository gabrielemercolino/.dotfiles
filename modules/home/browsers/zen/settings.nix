{ lib, ... }:
{
  flake.modules.homeManager = {
    zen =
      {
        config,
        user,
        ...
      }:
      let
        cfg = config.gab.browsers.zen;
      in
      {
        programs.zen-browser = lib.mkIf cfg.enable {
          profiles.${user.name}.settings = {
            # Welcome screen / onboarding
            "zen.welcome-screen.seen" = true;
            "zen.welcome-screen.always-show" = false;
            "browser.aboutwelcome.enabled" = false;
            "browser.startup.homepage_override.mstone" = "ignore";
            "browser.aboutConfig.showWarning" = false;

            # Extensions: no manual approval needed after the first install
            "extensions.autoDisableScopes" = 0;
            "extensions.enabledScopes" = 15;
            "extensions.postDownloadThirdPartyPrompt" = false;

            # View / layout (currently set by hand in the profile)
            "zen.view.compact.enable-at-startup" = true;
            "zen.view.sidebar-expanded" = false;
            "zen.view.use-single-toolbar" = false;
            "zen.view.drag-window-from-content" = false;
            "zen.glance.activation-method" = "none";

            # UI bits
            "browser.translations.automaticallyPopup" = false;
            "browser.preferences.experimental.hidden" = true;

            # Network: no prefetch/preconnect speculation
            "network.dns.disablePrefetch" = true;
            "network.http.speculative-parallel-limit" = 0;
            "network.prefetch-next" = false;
          };
        };
      };
  };
}

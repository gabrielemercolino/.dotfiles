{ lib, ... }:
{
  flake.modules.homeManager = {
    pi =
      { config, pkgs, ... }:
      let
        cfg = config.gab.cli.pi;
        agentDir = "${config.xdg.configHome}/pi/agent";

        spec = "@rexvane/piweb@0.3.45";
        prefix = "${config.xdg.dataHome}/piweb";
        entrypoint = "${prefix}/bin/piweb";

        ensureInstall = pkgs.writeShellApplication {
          name = "piweb-ensure";
          runtimeInputs = [ pkgs.nodejs ];
          text = ''
            if [[ -x ${lib.escapeShellArg entrypoint} ]]; then
              exit 0
            fi

            mkdir -p ${lib.escapeShellArg prefix}
            npm install -g --prefix ${lib.escapeShellArg prefix} \
              --no-audit --no-fund --loglevel=warn ${lib.escapeShellArg spec}
          '';
        };

        # Same entrypoint as the service: the launcher opens the login link for
        # an already running instance instead of starting a second one.
        piweb = pkgs.writeShellApplication {
          name = "piweb";
          runtimeInputs = [ pkgs.nodejs ];
          text = ''
            ${lib.getExe ensureInstall}
            exec ${lib.escapeShellArg entrypoint} "$@"
          '';
        };

      in
      {
        options.gab.cli.pi.remote = {
          port = lib.mkOption {
            type = lib.types.port;
            default = 30141;
            description = "Port PiWeb listens on";
          };

          publicUrl = lib.mkOption {
            type = lib.types.str;
            example = "https://piweb.example.com";
            description = "Public origin PiWeb is reached at. Also whitelists the origin's hostname";
          };
        };

        config = lib.mkIf (cfg.enable && cfg.remote.enable) {
          home.packages = [ piweb ];

          systemd.user.services.piweb = {
            Unit = {
              Description = "PiWeb, web UI for Pi";
              After = [ "network-online.target" ];
              Wants = [ "network-online.target" ];
            };

            Service =
              let
                startArgs = [
                  "${piweb}/bin/piweb"
                  "-p"
                  (toString cfg.remote.port)
                  "--no-open"
                  "--public-url"
                  cfg.remote.publicUrl
                ];
              in
              {

                ExecStartPre = lib.getExe ensureInstall;
                ExecStart = lib.concatStringsSep " " startArgs;
                Environment = [
                  "PI_CODING_AGENT_DIR=${agentDir}"
                  # PiWeb's in-app update runs `npm install -g`; keep it inside
                  # this prefix instead of npm's read-only global default.
                  "npm_config_prefix=${prefix}"
                  # The Cloudflare tunnel is managed by NixOS; skip PiWeb's own
                  # LAN proxy and quick tunnel.
                  "PIWEB_REMOTE_LAN=0"
                ];
                # First start installs the package; do not cut it off.
                TimeoutStartSec = "0";
                Restart = "on-failure";
                RestartSec = "10s";
              };

            Install.WantedBy = [ "default.target" ];
          };
        };
      };
  };
}

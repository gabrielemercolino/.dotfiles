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

        # Same entrypoint as the service: the launcher opens the login link for
        # an already running instance instead of starting a second one.
        # The install runs inline here.
        piweb = pkgs.writeShellApplication {
          name = "piweb";
          runtimeInputs = [ pkgs.nodejs ];
          text = ''
            if [[ ! -x ${lib.escapeShellArg entrypoint} ]]; then
              mkdir -p ${lib.escapeShellArg prefix}
              npm install -g --prefix ${lib.escapeShellArg prefix} \
                --no-audit --no-fund --loglevel=warn ${lib.escapeShellArg spec}
            fi

            exec ${lib.escapeShellArg entrypoint} "$@"
          '';
        };

        # The instance rewrites <agentDir>/web-launch/<port>.token on every
        # redemption, so the token cannot be pinned.
        # This generates a QR code from the current one
        piwebLogin = pkgs.writeShellApplication {
          name = "piweb-login";
          runtimeInputs = [
            pkgs.coreutils
            pkgs.qrencode
          ];
          text = ''
            tokenFile=${lib.escapeShellArg "${agentDir}/web-launch/${toString cfg.remote.port}.token"}
            publicUrl=${lib.escapeShellArg cfg.remote.publicUrl}

            if [[ ! -r $tokenFile ]]; then
              printf 'piweb-login: no launch token at %s\n' "$tokenFile" >&2
              printf 'Start the service first: systemctl --user start piweb\n' >&2
              exit 1
            fi

            url="$publicUrl/?token=$(cat "$tokenFile")"
            printf '%s\n\n' "$url"
            qrencode -t ansiutf8 "$url"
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
          home.packages = [
            piweb
            piwebLogin
          ]
          ++ config.programs.pi-coding-agent.extraPackages;

          # Fixed HMAC key for session cookies and pairing codes,
          # so sessions survive a wiped agent dir
          sops.secrets."piweb/secret" = { };

          systemd.user.services.piweb = {
            Unit = {
              Description = "PiWeb, web UI for Pi";
              After = [ "network-online.target" ];
              Wants = [ "network-online.target" ];
              X-Restart-Triggers = [
                piweb
                config.sops.secrets."piweb/secret".path
              ]
              ++ config.programs.pi-coding-agent.extraPackages;
              X-SwitchMethod = "restart";
            };

            Service = {
              ExecStart = lib.concatStringsSep " " [
                "${piweb}/bin/piweb"
                "-p"
                (toString cfg.remote.port)
                "--no-open"
                "--public-url"
                cfg.remote.publicUrl
              ];
              Environment = [
                "PI_CODING_AGENT_DIR=${agentDir}"
                "PI_WEB_SECRET_FILE=${config.sops.secrets."piweb/secret".path}"
                # Artifacts go to /tmp
                "PI_DATA_AGENT_ALLOWED_PATHS=${config.home.sessionVariables.PI_DATA_AGENT_ALLOWED_PATHS or "/tmp"}"
                # PiWeb's in-app update runs `npm install -g`. Must keep it inside
                # this prefix instead of npm's read-only global default
                "npm_config_prefix=${prefix}"
                # A Cloudflare tunnel already handles remote access
                "PIWEB_REMOTE_LAN=0"
              ];
              # First start installs the package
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

{ self, lib, ... }:
let
  inherit (self.modules) nixos homeManager;
  inherit (lib) getExe;
in
{
  hosts.chromebook = {
    system = "x86_64-linux";

    audio = "pipewire";

    performance = "low";

    localization = {
      keyboard.layout = "it";
      locale = "it_IT.UTF-8";
      time.zone = "Europe/Rome";
    };

    user = {
      name = "gabriele";
      email = "ciruzzo032@noreply.codeberg.org";
    };

    theme = "roathe-dark";

    nixos =
      { pkgs, user, ... }:
      {
        imports = with nixos; [
          ./_hardware-configuration.nix
          style
          gaming
          login
          cli
          apps
          services
        ];

        # Gemini Lake (N5030): no AVX2, so x86_64-v2 is the highest usable arch
        boot.kernelPackages = pkgs.cachyosKernels.linuxPackages-cachyos-bore-lto-x86_64-v2;

        hardware.graphics.extraPackages = [
          pkgs.intel-media-driver
          pkgs.libvdpau-va-gl
        ];
        hardware.graphics.extraPackages32 = [ pkgs.pkgsi686Linux.intel-media-driver ];

        # use zsh
        users.defaultUserShell = pkgs.zsh;
        programs.zsh.enable = true;

        services.upower.enable = true;

        sops.secrets = { };

        programs.wireshark = {
          enable = true;
        };
        users.users.${user.name}.extraGroups = [ "wireshark" ];

        gab = {
          kernel = {
            # scx.enable = true;
          };

          cli = {
            bashmount.enable = true;
          };

          apps = {
            corectrl.enable = true;
          };

          gaming = {
            steam.enable = true;
          };

          services = {
            ssh.enable = true;
            direnv.enable = true;
            docker.enable = true;
          };

          login.sddm.enable = true;
        };

        # root is tmpfs, everything else lives on /persistent
        gab.preservation = {
          directories = [
            "/var/lib/docker"
            "/var/lib/tailscale"
            "/var/lib/sddm"
          ];
        };

        services = {
          xserver.excludePackages = [ pkgs.xterm ];

          logind.settings.Login = {
            HandlePowerKey = "ignore"; # don’t shutdown when power button is short-pressed
          };

          tailscale.enable = true;
        };

        environment.systemPackages = [
          pkgs.moonlight-qt
          pkgs.wireshark
          pkgs.intel-gpu-tools
          pkgs.libva-utils
        ];
      };

    home =
      {
        pkgs,
        user,
        host,
        ...
      }:
      {
        imports = with homeManager; [
          style
          editors
          browsers
          wm
          cli
          shell
          socials
          music
          services
        ];

        home.packages = with self.packages.${host.system}; [ cisco-packet-tracer ];

        programs.git = {
          enable = true;
          settings.user = {
            inherit (user) name email;
          };
        };

        programs.jujutsu = {
          enable = true;
          settings.user = {
            inherit (user) name email;
          };
        };

        # root is tmpfs: the age key lives on the persistent volume
        sops.age.keyFile = "/persistent/sops/age/keys.txt";

        sops.secrets = {
          "ssh/priv".path = "/home/${user.name}/.ssh/id_ed25519";
          "ssh/pub".path = "/home/${user.name}/.ssh/id_ed25519.pub";
        };

        gab = {
          editors = {
            helix.enable = true;
          };

          browsers = {
            zen.enable = true;
          };

          socials = {
            telegram.enable = true;
          };

          cli = {
            hermes.enable = true;
            yazi.enable = true;
            pi = {
              enable = true;
              rea.native.enable = true;
            };
          };

          music = {
            mpd.enable = true;
            ncmpcpp.enable = true;
          };

          services = {
            resilio.enable = true;
          };

          shell = {
            zsh.enable = true;

            aliases = {
              ls = "${getExe pkgs.eza} --icons";
              ll = "${getExe pkgs.eza} -l --icons";
              la = "${getExe pkgs.eza} -la --icons";

              cd = "z"; # from zoxide
            };
          };

          wm = {
            umbriel = {
              enable = true;
              monitors = [
                {
                  output = "eDP-1";
                  mode = "1920x1080@60";
                  position = [
                    0
                    0
                  ];
                  scale = 1.0;
                }
              ];
            };

            hyprland = {
              enable = true;
              monitors = [
                {
                  output = "eDP-1";
                  mode = "1920x1080@60";
                  position = "auto";
                }
                {
                  output = "DP-2";
                  mode = "1920x1080@60";
                  position = "auto";
                  mirror = "eDP-1";
                }
              ];
            };
          };
        };
      };
  };
}

{ self, ... }:
{
  flake.modules.homeManager = {
    core.imports = [ self.modules.homeManager.vcs ];

    vcs =
      { config, user, ... }:
      {
        programs = {
          git = {
            enable = true;
            settings.user = {
              inherit (user) name email;
            };
          };

          jujutsu = {
            enable = true;
            settings.user = {
              inherit (user) name email;
            };
          };

          gh = {
            enable = true;
            settings.git_protocol = "ssh";
          };
        };

        sops = {
          secrets."gh/token" = { };

          templates."gh-hosts" = {
            path = "${config.xdg.configHome}/gh/hosts.yml";
            mode = "0600";
            content = ''
              github.com:
                users:
                  ${user.name}:
                    oauth_token: ${config.sops.placeholder."gh/token"}
                git_protocol: ssh
                user: ${user.name}
            '';
          };
        };
      };
  };
}

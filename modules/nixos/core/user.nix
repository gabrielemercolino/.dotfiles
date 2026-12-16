{ self, lib, ... }:
{
  flake.modules.nixos = {
    core.imports = [ self.modules.nixos.user ];
    user =
      { config, user, ... }:
      {
        users.users.${user.name} = {
          isNormalUser = true;
          description = user.name;
          extraGroups = [ "wheel" ];
          hashedPasswordFile = config.sops.secrets."user/password".path;
        };

        # /etc/shadow starts empty on every boot, so the hash cannot live in
        # mutable state. sops installs neededForUsers secrets during
        # activation, before users are created; mutableUsers=false makes it
        # rewrite the entry instead of keeping the stale one.
        users.mutableUsers = false;
        sops.secrets."user/password".neededForUsers = true;

        services.getty.autologinUser = lib.mkDefault user.name;
      };
  };
}

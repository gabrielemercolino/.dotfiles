{ inputs, ... }:
{
  hosts.home-server.nixos =
    { config, user, ... }:
    let
      mainDir = "/tank/tangled";
    in
    {
      imports = [ inputs.tangled.nixosModules.knot-rs ];

      sops = {
        secrets."tangled/master_key" = { };
        templates."tangled.env".content = "KNOT_MASTER_KEY=${config.sops.placeholder."tangled/master_key"}";
      };

      services.tangled.knot-rs = {
        enable = true;
        user = "tangled";
        environmentFile = config.sops.templates."tangled.env".path;
        stateDir = mainDir;
        settings = {
          server = {
            hostname = "tangled.ciruzzo.win";
            admins = [ "did:plc:3auehbknvame3xecw73rrfbm" ];
            ssh_listen_addr = "127.0.0.1:2222"; # port 22 taken by forgejo
          };
          atproto.plc_directory = "https://plc.directory";
          contact.email = user.email;
          xrpc = {
            trusted_proxy_header = "x-forwarded-for";
            trusted_proxies = [
              "127.0.0.1"
              "::1"
            ];
          };
        };
      };

      systemd.services.knot-rs = {
        after = [ "zfs-mount.service" ];
        requires = [ "zfs-mount.service" ];
      };
    };
}

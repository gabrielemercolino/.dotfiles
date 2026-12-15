{ self, ... }:
{
  flake.modules.nixos = {
    core.imports = [ self.modules.nixos.bluetooth ];

    bluetooth = {
      preservation.preserveAt."/persistent".directories = [ "/var/lib/bluetooth" ];

      hardware.bluetooth = {
        enable = true;
        powerOnBoot = false;
      };
    };
  };
}

{ self, lib, ... }:
{
  flake.modules.nixos = {
    core.imports = [ self.modules.nixos.graphics ];

    graphics =
      { host, ... }:
      {
        config = lib.mkIf (!host.headless) {
          hardware.graphics = {
            enable = true;
            enable32Bit = true;
          };
        };
      };
  };
}

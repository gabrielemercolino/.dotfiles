{ self, inputs, ... }:
{
  flake.modules.homeManager = {
    core.imports = [ self.modules.homeManager.sops ];

    sops =
      {
        config,
        lib,
        host,
        osConfig,
        ...
      }:
      {
        imports = [ inputs.sops-nix.homeManagerModules.sops ];

        sops = {
          defaultSopsFile = self.outPath + "/secrets/${host.name}.yaml";
          defaultSopsFormat = "yaml";
          age.keyFile = lib.mkDefault osConfig.sops.age.keyFile;
        };

        home.sessionVariables.SOPS_AGE_KEY_FILE = config.sops.age.keyFile;
      };
  };
}

{
  perSystem =
    { pkgs, ... }:
    {
      # Zero dependencies: the standard library is enough, no uv and no venv.
      packages.a0lite-unwrapped = pkgs.stdenvNoCC.mkDerivation {
        pname = "a0lite-unwrapped";
        version = "0.12.0";

        src = pkgs.fetchFromGitHub {
          owner = "agent0ai";
          repo = "a0lite";
          rev = "5209b5040418c6da01cac208cac7d56bab61c737";
          hash = "sha256-PJJ2cCLpSxVqbOPrKiDNf4eanDTuEXTIfZgSrxn8IoU=";
        };

        dontBuild = true;

        installPhase = ''
          runHook preInstall
          mkdir -p $out/share/a0lite
          cp -r a0lite $out/share/a0lite/
          runHook postInstall
        '';
      };
    };
}

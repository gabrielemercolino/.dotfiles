{
  perSystem =
    { pkgs, ... }:
    {
      packages.ailerons-font = pkgs.stdenv.mkDerivation {
        pname = "ailerons-font";
        version = "1.0";

        dontUnpack = true;
        dontBuild = true;

        src = pkgs.fetchurl {
          name = "Ailerons-Typeface.otf";
          urls = [
            "https://fonts.cdnfonts.com/s/88495/Ailerons-Typeface.otf"
            "https://befonts.com/wp-content/uploads/2022/09/ailerons-typeface.otf"
          ];
          hash = "sha256-uvzPf7V1MahDIhJQhDekpuh99+eRJQo3vXFaIBiymSQ=";
        };

        installPhase = ''
          runHook preInstall
          install -Dm644 "$src" "$out/share/fonts/opentype/Ailerons-Typeface.otf"
          runHook postInstall
        '';
      };
    };
}

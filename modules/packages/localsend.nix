{
  perSystem =
    { pkgs, lib, ... }:
    {
      packages.localsend = pkgs.symlinkJoin {
        name = "localsend-${pkgs.localsend.version}-wrapped";
        paths = [ pkgs.localsend ];
        nativeBuildInputs = [ pkgs.makeWrapper ];
        inherit (pkgs.localsend) meta;

        postBuild = ''
          rm "$out/bin/localsend_app"
          makeWrapper ${pkgs.localsend}/bin/localsend_app "$out/bin/localsend_app" \
            --prefix LD_LIBRARY_PATH : "${lib.makeLibraryPath [ pkgs.zlib ]}"
        '';
      };
    };
}

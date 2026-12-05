{
  perSystem =
    { pkgs, ... }:
    {
      packages.installer = pkgs.buildGoModule {
        pname = "installer";
        version = "0.1.0";
        src = ./installer;
        vendorHash = "sha256-RNbS40G+8rtwlSJgYLN1puTCytGfXdagQTEs6sIXwnM=";

        nativeBuildInputs = [ pkgs.makeWrapper ];

        postFixup = ''
          wrapProgram "$out/bin/installer" \
            --prefix PATH : ${
              pkgs.lib.makeBinPath [
                pkgs.sops
                pkgs.util-linux
              ]
            }
        '';

        meta = {
          description = "NixOS live installer TUI";
          mainProgram = "installer";
        };
      };
    };
}

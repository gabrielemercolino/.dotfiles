{
  perSystem =
    { pkgs, ... }:
    let
      version = "2026.1210.7238";
    in
    {
      # Upstream release bundle: it ships its own libtdjson, calls engine, FFmpeg
      # and OpenSSL in lib/ beside the executable, which finds them through
      # RUNPATH $ORIGIN/lib. Only glibc and the desktop libraries are patched in,
      # so no rebuild of the Rust/TDLib stack is needed.
      packages.quill = pkgs.stdenvNoCC.mkDerivation {
        pname = "quill";
        inherit version;

        src = pkgs.fetchurl {
          url = "https://github.com/shinycake/quill/releases/download/v${version}/quill-linux-x86_64-bundle.tar.gz";
          hash = "sha256-jPgcGb3Wmoi8tp//LQ4CqzcoSeRSvGEGMIcvh4fLJKA=";
        };

        nativeBuildInputs = with pkgs; [
          autoPatchelfHook
          makeWrapper
        ];

        buildInputs = with pkgs; [
          # quill
          alsa-lib
          libpulseaudio
          libxkbcommon
          libxcb
          zlib
          glib
          # lifted by libquill_calls.so (calls, screen sharing)
          libx11
          libxcomposite
          libxdamage
          libxext
          libxfixes
          libxrandr
          libxtst
          # lifted by quill-webview (mini apps)
          cairo
          gdk-pixbuf
          gtk3
          libsoup_3
          webkitgtk_4_1
        ];

        # GPUI loads the Wayland client library and the Vulkan loader at
        # runtime, so they have to sit in the RUNPATH even though nothing links
        # them.
        runtimeDependencies = [
          pkgs.vulkan-loader
          pkgs.wayland
        ];

        dontStrip = true;

        # keep upstream's $ORIGIN/lib RUNPATH: the bundle's own libtdjson, calls
        # engine, FFmpeg and OpenSSL live there
        autoPatchelfFlags = [ "--preserve-origin" ];

        installPhase = ''
          runHook preInstall

          mkdir -p $out/opt
          cp -a . $out/opt/quill
          makeWrapper $out/opt/quill/quill $out/bin/quill \
            --prefix XDG_DATA_DIRS : "${pkgs.gsettings-desktop-schemas}/share"

          mkdir -p $out/share
          cp -r share/icons $out/share

          mkdir -p $out/share/applications
          substitute share/applications/org.shinycake.quill.desktop \
            $out/share/applications/org.shinycake.quill.desktop \
            --replace-fail "Exec=quill %u" "Exec=$out/bin/quill %u" \
            --replace-fail "Exec=quill --quit" "Exec=$out/bin/quill --quit"

          runHook postInstall
        '';

        meta = {
          description = "Fast Telegram desktop client written in Rust on GPUI";
          homepage = "https://github.com/shinycake/quill";
          license = pkgs.lib.licenses.mit;
          mainProgram = "quill";
          platforms = [ "x86_64-linux" ];
          sourceProvenance = [ pkgs.lib.sourceTypes.binaryNativeCode ];
        };
      };
    };
}

{
  perSystem =
    { pkgs, ... }:
    let
      version = "1.0.0-nightly.20261210.125";

      # Upstream ships a Tauri AppImage with no bundled libraries: everything
      # (GTK4, WebKitGTK 6, GStreamer, ALSA, Pulse) comes from the host. Wrapping
      # the prebuilt binary avoids rebuilding the whole Rust stack.
      appimage = pkgs.fetchurl {
        url = "https://github.com/ViceVerse-cz/Serein/releases/download/v${version}/serein-v${version}-Linux-X64.AppImage";
        hash = "sha256-4nWWmjtV8Xh3kco034sgKGBEl/O29UjDxdqgjr7DIs8=";
      };

      contents = pkgs.appimageTools.extract {
        pname = "serein";
        inherit version;
        src = appimage;
      };
    in
    {
      packages.serein = pkgs.appimageTools.wrapType2 {
        pname = "serein";
        inherit version;
        src = appimage;

        extraPkgs =
          _: with pkgs; [
            # webview
            gtk4
            webkitgtk_6_0
            libsoup_3
            glib
            gsettings-desktop-schemas
            # media playback and voice (NEEDED by the binary itself)
            alsa-lib
            libpulseaudio
            gst_all_1.gstreamer
            gst_all_1.gst-plugins-base
            gst_all_1.gst-plugins-good
            gst_all_1.gst-plugins-bad
            gst_all_1.gst-libav
            # webkit compositing
            vulkan-loader
            # file pickers (rfd, dlopened)
            dbus
          ];

        extraInstallCommands = ''
          install -Dm444 ${contents}/usr/share/applications/cz.viceverse.serein.desktop \
            $out/share/applications/cz.viceverse.serein.desktop
          substituteInPlace $out/share/applications/cz.viceverse.serein.desktop \
            --replace-fail "Exec=serein" "Exec=$out/bin/serein" \
            --replace-fail "Name=Serein" "Name=Discord"

          mkdir -p $out/share
          cp -r ${contents}/usr/share/icons $out/share/icons
        '';

        meta = {
          mainProgram = "serein";
          platforms = [ "x86_64-linux" ];
        };
      };
    };
}

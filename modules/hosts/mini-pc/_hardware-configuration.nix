# Based on nixos-generate-config. Disk layout and mounts live in disko.nix.
{
  config,
  lib,
  pkgs,
  modulesPath,
  ...
}:
{
  imports = [
    (modulesPath + "/installer/scan/not-detected.nix")
  ];

  boot = {
    initrd.availableKernelModules = [
      "nvme"
      "xhci_pci"
      "ahci"
      "thunderbolt"
      "usbhid"
      "usb_storage"
      "sd_mod"
      "uas"
      "usb_common"
      "usbcore"
      "typec"
    ];
    initrd.kernelModules = [
      "thunderbolt"
      "uas"
      "usb_storage"
    ];
    kernelModules = [ "kvm-amd" ];
    extraModulePackages = [ ];
    zswap = {
      enable = true;
      compressor = "zstd";
      maxPoolPercent = 20;
    };
  };

  services.udev.extraRules = ''
    # Shorter SCSI timeout for RTL9210 enclosures
    ACTION=="add", SUBSYSTEM=="scsi", ATTRS{idVendor}=="0bda", ATTRS{idProduct}=="9210", ATTR{timeout}="15"
    # Enable TRIM/UNMAP for ASM236X USB NVMe enclosures
    ACTION=="add|change", SUBSYSTEM=="scsi", ATTR{type}=="0", ATTRS{idVendor}=="174c", ATTRS{idProduct}=="2362", ATTR{provisioning_mode}="unmap"
  '';

  # Enables DHCP on each ethernet and wireless interface. In case of scripted networking
  # (the default) this is the recommended approach. When using systemd-networkd it's
  # still possible to use this option, but it's recommended to use it in conjunction
  # with explicit per-interface declarations with `networking.interfaces.<interface>.useDHCP`.
  networking.useDHCP = lib.mkDefault true;
  # networking.interfaces.enp2s0.useDHCP = lib.mkDefault true;
  # networking.interfaces.wlp3s0.useDHCP = lib.mkDefault true;

  nixpkgs.hostPlatform = lib.mkDefault "x86_64-linux";
  hardware.cpu.amd.updateMicrocode = lib.mkDefault config.hardware.enableRedistributableFirmware;
}

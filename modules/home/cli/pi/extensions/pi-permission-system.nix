{ lib, ... }:
let
  rules = {
    readers = {
      # Read-only: no argument turns these into a writer.
      allowed = {
        text = [
          "cat"
          "head"
          "tail"
          "tac"
          "rev"
          "nl"
          "wc"
          "uniq"
          "tr"
          "cut"
          "paste"
          "join"
          "comm"
          "fold"
          "expand"
          "unexpand"
          "column"
          "numfmt"
          "strings"
          "file"
          "od"
          "hexdump"
          "xxd"
          "jq"
          "diff"
          "grep"
          "egrep"
          "fgrep"
          "rg"
          "ag"
          "zcat"
          "bzcat"
          "xzcat"
          "zstdcat"
        ];

        checksum = [
          "cksum"
          "md5sum"
          "sha1sum"
          "sha256sum"
          "sha512sum"
          "b2sum"
          "base32"
          "base64"
          "basenc"
        ];

        filesystem = [
          "ls"
          "stat"
          "pwd"
          "basename"
          "dirname"
          "realpath"
          "readlink"
          "du"
          "df"
          "tree"
        ];

        system = [
          "which"
          "type"
          "command -v"
          "echo"
          "printf"
          "test"
          "true"
          "false"
          "uname"
          "hostname"
          "id"
          "whoami"
          "printenv"
          "date"
          "uptime"
          "free"
          "ps"
          "pgrep"
        ];
      };

      # Command, with the flags that make it write. Each flag becomes a deny
      # rule for that command; an empty list is a command with no such flag.
      guarded = {
        find = [
          "-delete"
          "-fprint"
          "-fls"
        ];
        fd = [ ];
        sed = [ "-i" ];
        sort = [
          "-o"
          "--output"
        ];
        journalctl = [ "--vacuum" ];
        xxd = [ "-r" ];
        "systemctl status" = [ ];
      };
    };

    # Shell state and navigation: cheap, and nothing leaves the box.
    shellState = [
      "cd"
      "export"
      "unset"
    ];

    # Never silent, whatever else matches.
    asks = [
      "sudo"
    ];

    # Always refused.
    denies = [
      "rm -rf"
    ];

    # Outside-CWD roots usable freely, read and write.
    externalRoots = [
      "/nix/store"
      "/tmp"
    ];
  };

  # `mkRules action [ "cmd" … ]` → { "cmd *" = action; … }
  mkRules = action: cmds:
    cmds
    |> (map (cmd: {
      name = "${cmd} *";
      value = action;
    }))
    |> builtins.listToAttrs;

  # Each guarded command's write flags become deny rules for that command.
  flagDenies = rules.readers.guarded
    |> (builtins.mapAttrs (
      cmd: flags:
      map (flag: {
        name = "${cmd} ${flag}*";
        value = "deny";
      }) flags
    ))
    |> builtins.attrValues
    |> builtins.concatLists
    |> builtins.listToAttrs;

  allowedBash = [
    (builtins.concatLists (builtins.attrValues rules.readers.allowed))
    (builtins.attrNames rules.readers.guarded)
    rules.shellState
  ]
  |> builtins.concatLists
  |> (mkRules "allow");

  allowedRoots = rules.externalRoots
    |> (builtins.concatMap (root: [
      root
      "${root}/*"
    ]))
    |> (map (path: {
      name = path;
      value = "allow";
    }))
    |> builtins.listToAttrs;

  bashRules = [
    { "*" = "ask"; }
    allowedBash
    flagDenies
    (mkRules "deny" rules.denies)
    (mkRules "ask" rules.asks)
  ]
  |> (builtins.foldl' (acc: rule: acc // rule) { });
in
{
  flake.modules.homeManager = {
    pi =
      { config, pkgs, ... }:
      let
        cfg = config.gab.cli.pi;
      in
      {
        config = lib.mkIf cfg.enable {
          programs.pi-coding-agent = {
            extraPackages = [ pkgs.nodejs ];
            settings.packages = [ "npm:@gotgenes/pi-permission-system" ];
          };

          xdg.configFile."pi/agent/extensions/pi-permission-system/config.json".text = builtins.toJSON {
            permission = {
              "*" = "allow";
              path = {
                "*" = "allow";
                "*.env" = "deny";
                "*.env.*" = "deny";
                "*.env.example" = "allow";
              };
              bash = bashRules;
              external_directory = { "*" = "ask"; } // allowedRoots;
              external_directory_read = allowedRoots;
            };
          };
        };
      };
  };
}

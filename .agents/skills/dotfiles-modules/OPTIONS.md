# Options

All own options live under `gab.*`. The path mirrors the module: a module
registered in collector `<collector>` with name `<name>` owns
`options.gab.<collector>.<name>`. Core and standalone modules have no collector
segment (`gab.kernel`, `gab.preservation`, `gab.style`, `gab.shell`,
`gab.dashboard`). Enable flags use `mkEnableOption` + `mkIf`:

```nix
options.gab.cli.foo = { enable = lib.mkEnableOption "foo"; };
config = lib.mkIf cfg.enable { ... };
```

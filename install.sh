#!/usr/bin/env bash
set -eu

repo="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)"
exec nix --extra-experimental-features 'nix-command flakes pipe-operators' run "$repo#installer" -- --flake-dir "$repo" "$@"

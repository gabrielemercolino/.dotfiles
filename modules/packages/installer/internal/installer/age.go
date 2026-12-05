package installer

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

type ageKey []byte

func readKey(path string) (ageKey, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("age key: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("the age key path must point to a regular file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("age key: %w", err)
	}
	defer f.Close()
	const limit = 64 * 1024
	key, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, fmt.Errorf("age key: %w", err)
	}
	if len(bytes.TrimSpace(key)) == 0 || len(key) > limit {
		return nil, fmt.Errorf("the age key file is empty or too large")
	}
	return key, nil
}

func (key ageKey) verify(ctx context.Context, secret string) error {
	cmd := exec.CommandContext(ctx, "sops", "decrypt", secret)
	// Pass the identity over stdin, not via argv, an environment value, or a
	// temporary file. Ignore the caller's SOPS overrides and default key files.
	cmd.Env = []string{
		"PATH=" + os.Getenv("PATH"), "HOME=/nonexistent",
		"XDG_CONFIG_HOME=/nonexistent", "SOPS_AGE_KEY_FILE=/dev/stdin",
	}
	cmd.Stdin = bytes.NewReader(key)
	cmd.Stdout = io.Discard
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("SOPS could not decrypt the selected host's secrets with the supplied age key: %w", err)
	}
	return nil
}

// These scripts operate on the fixed destination only, under passwordless sudo.
// Reject symlinks before checking or writing the key.
const keyGuard = `set -eu
for path in /mnt /mnt/persistent /mnt/persistent/sops /mnt/persistent/sops/age "$1"; do
  if [ -L "$path" ]; then
    echo "Refusing to use symlink: $path" >&2
    exit 1
  fi
done
if [ -e "$1" ] && [ ! -f "$1" ]; then
  echo "The target age key is not a regular file" >&2
  exit 1
fi
`

func (key ageKey) differsFromDestination(ctx context.Context) (bool, error) {
	script := keyGuard + `
if [ ! -e "$1" ]; then
  printf '%s\n' missing
elif cmp -s -- "$1" -; then
  printf '%s\n' same
else
  [ "$?" -eq 1 ] || exit 1
  printf '%s\n' different
fi
`
	cmd := exec.CommandContext(ctx, "sudo", "-n", "--", "sh", "-c", script, "installer-key", mountRoot+keyFile)
	cmd.Stdin = bytes.NewReader(key)
	out, err := cmd.Output()
	if err != nil {
		return false, keyCommandError("inspect the destination key", err)
	}
	switch strings.TrimSpace(string(out)) {
	case "missing", "same":
		return false, nil
	case "different":
		return true, nil
	default:
		return false, fmt.Errorf("could not determine the destination key state")
	}
}

func (key ageKey) install(ctx context.Context, replace bool) error {
	script := keyGuard + `
umask 077
dir=${1%/*}
mkdir -p -- "$dir"
tmp=$(mktemp -- "$dir/.age-key.XXXXXXXX")
trap 'rm -f -- "$tmp"' EXIT
cat > "$tmp"
if [ -e "$1" ]; then
  if [ "$2" != yes ] && ! cmp -s -- "$tmp" "$1"; then
    echo "A different key is present and was not approved for replacement" >&2
    exit 1
  fi
  mv -T -- "$tmp" "$1"
else
  ln -T -- "$tmp" "$1"
fi
`
	permission := "no"
	if replace {
		permission = "yes"
	}
	cmd := exec.CommandContext(ctx, "sudo", "-n", "--", "sh", "-c", script, "installer-key", mountRoot+keyFile, permission)
	cmd.Stdin = bytes.NewReader(key)
	if _, err := cmd.Output(); err != nil {
		return keyCommandError("install the supplied age key", err)
	}
	return nil
}

func keyCommandError(action string, err error) error {
	if exit, ok := err.(*exec.ExitError); ok {
		return fmt.Errorf("could not %s: %s", action, strings.TrimSpace(string(exit.Stderr)))
	}
	return fmt.Errorf("could not %s: %w", action, err)
}

#!/usr/bin/env bash
set -euo pipefail

root=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/../.." && pwd -P)
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
app_id=io.github.pavlith.milo.platform
# Include spaces and percent signs to exercise Desktop Entry quoting.
checkout="$tmp/dev checkout %"
package="$tmp/release"
export HOME="$tmp/user home"
export XDG_DATA_HOME="$tmp/custom data"
mkdir -p "$checkout/build/linux" "$checkout/desktop" "$package" "$HOME"
cp "$root/build/linux/install.sh" "$root/build/linux/$app_id.desktop" "$checkout/build/linux/"
cp "$root/desktop/icon.svg" "$root/desktop/icon.png" "$checkout/desktop/"
cp "$root/build/linux/install.sh" "$root/build/linux/$app_id.desktop" "$root/desktop/icon.svg" "$root/desktop/icon.png" "$package/"
printf '#!/bin/sh\nexit 0\n' > "$package/milo"
chmod +x "$package/milo"
desktop=$XDG_DATA_HOME/applications/$app_id.desktop

# Dev registration works before the binary exists and is repeatable.
bash "$checkout/build/linux/install.sh" --dev
grep -Fxq "Exec=\"$tmp/dev checkout %%/bin/milo\"" "$desktop"
grep -Fxq "Icon=$app_id" "$desktop"
grep -Fxq "StartupWMClass=$app_id" "$desktop"
grep -Fxq 'X-Milo-Development=true' "$desktop"
! grep -q '^TryExec=' "$desktop"
svg=$XDG_DATA_HOME/icons/hicolor/scalable/apps/$app_id.svg
png=$XDG_DATA_HOME/icons/hicolor/256x256/apps/$app_id.png
cmp "$root/desktop/icon.svg" "$svg"
cmp "$root/desktop/icon.png" "$png"
before=$(stat -c '%i %Y' "$desktop")
bash "$checkout/build/linux/install.sh" --dev
[[ $(stat -c '%i %Y' "$desktop") == "$before" ]]

# Explicit release installation replaces a managed development launcher.
bash "$package/install.sh"
[[ -x $HOME/.local/bin/milo ]]
cmp "$package/milo" "$HOME/.local/bin/milo"
grep -Fxq "Exec=\"$HOME/.local/bin/milo\"" "$desktop"
! grep -q '^X-Milo-Development=' "$desktop"
cp "$desktop" "$tmp/installed.desktop"
bash "$checkout/build/linux/install.sh" --dev
cmp "$desktop" "$tmp/installed.desktop"

# Default XDG location and relative invalid XDG_DATA_HOME fallback.
unset XDG_DATA_HOME
bash "$checkout/build/linux/install.sh" --dev
[[ -f $HOME/.local/share/applications/$app_id.desktop ]]
export XDG_DATA_HOME=relative
bash "$checkout/build/linux/install.sh" --dev
[[ -f $HOME/.local/share/icons/hicolor/256x256/apps/$app_id.png ]]

if command -v desktop-file-validate >/dev/null 2>&1; then
    desktop-file-validate "$desktop"
    desktop-file-validate "$HOME/.local/share/applications/$app_id.desktop"
fi
printf '%s\n' 'Milo desktop integration tests passed.'

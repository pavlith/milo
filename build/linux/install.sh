#!/usr/bin/env bash
set -euo pipefail

app_id=io.github.pavlith.milo.platform
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
mode=${1:---install}
if [[ $# -gt 1 || ( $mode != --dev && $mode != --install ) ]]; then
    echo "Usage: $0 [--dev | --install]" >&2
    exit 2
fi

# XDG base directories must be absolute. No system directories or sudo.
data_home=${XDG_DATA_HOME:-$HOME/.local/share}
[[ $data_home == /* ]] || data_home=$HOME/.local/share
desktop=$data_home/applications/$app_id.desktop
if [[ $mode == --dev ]]; then
    root=$(cd -- "$script_dir/../.." && pwd -P)
    binary=$root/bin/milo
    template=$script_dir/$app_id.desktop
    svg=$root/desktop/icon.svg
    png=$root/desktop/icon.png
else
    binary=$HOME/.local/bin/milo
    template=$script_dir/$app_id.desktop
    svg=$script_dir/icon.svg
    png=$script_dir/icon.png
fi

for resource in "$template" "$svg" "$png"; do
    [[ -f $resource ]] || { echo "Missing Milo resource: $resource" >&2; exit 1; }
done

# Desktop Entry Exec quoting is not shell quoting. Escape both the desktop
# value layer and the argument layer; percent signs must not become field codes.
quote_exec() {
    local value=$1 char i
    if [[ $value == *[[:cntrl:]]* ]]; then
        echo "Milo executable path contains unsupported control characters" >&2
        return 1
    fi
    printf '"'
    for ((i=0; i<${#value}; i++)); do
        char=${value:i:1}
        case "$char" in
            '\') printf '%s' '\\\\' ;;
            '"'|'$'|$'\x60') printf '%s%s' '\\' "$char" ;;
            '%') printf '%%%%' ;;
            *) printf '%s' "$char" ;;
        esac
    done
    printf '"'
}
exec_path=$(quote_exec "$binary")
# GLib checks the executable in Exec even without TryExec. Keep the dev
# desktop entry discoverable while task clean or Wake removes bin/milo.
if [[ $mode == --dev ]]; then
    exec_path="/usr/bin/env $exec_path"
fi

icons_changed=false
install_resource() {
    if ! cmp -s -- "$1" "$2"; then
        install -Dm644 -- "$1" "$2"
        icons_changed=true
    fi
}

if [[ $mode == --install ]]; then
    [[ -x $script_dir/milo ]] || { echo "Missing release executable: $script_dir/milo" >&2; exit 1; }
    install -Dm755 -- "$script_dir/milo" "$binary"
fi
theme_dir=$data_home/icons/hicolor
install_resource "$svg" "$theme_dir/scalable/apps/$app_id.svg"
install_resource "$png" "$theme_dir/256x256/apps/$app_id.png"
if [[ $icons_changed == true ]]; then
    # Notify icon-theme consumers even when the changed file is nested.
    touch -- "$theme_dir"
    if command -v gtk-update-icon-cache >/dev/null 2>&1; then
        gtk-update-icon-cache -f -t "$theme_dir" >/dev/null 2>&1 || true
    fi
fi

# Use an installed absolute icon in the development launcher so GNOME
# does not depend on a freshly rebuilt icon-theme cache.
icon_value=$app_id
if [[ $mode == --dev ]]; then
    icon_value=$theme_dir/scalable/apps/$app_id.svg
    if [[ $icon_value == *[[:cntrl:]]* ]]; then
        echo "Milo icon path contains unsupported control characters" >&2
        exit 1
    fi
    icon_value=${icon_value//\\/\\\\}
fi

# Development registration must not replace an installed or customized launcher.
if [[ $mode == --dev && -e $desktop ]] && ! grep -Fxq 'X-Milo-Development=true' "$desktop"; then
    if ! grep -Fxq "Icon=$app_id" "$desktop"; then
        echo "Existing Milo launcher preserved; update its Icon=$app_id or reinstall Milo." >&2
    fi
    exit 0
fi

mkdir -p -- "$(dirname -- "$desktop")"
staging=$(mktemp "$(dirname -- "$desktop")/.milo-desktop.XXXXXX")
trap 'rm -f -- "$staging"' EXIT
while IFS= read -r line || [[ -n $line ]]; do
    case "$line" in
        Exec=*) printf 'Exec=%s\n' "$exec_path" ;;
        Icon=*) printf 'Icon=%s\n' "$icon_value" ;;
        TryExec=*) ;; # Do not hide the dev launcher before the binary is built.
        *) printf '%s\n' "$line" ;;
    esac
done < "$template" > "$staging"
if [[ $mode == --dev ]]; then
    printf 'X-Milo-Development=true\n' >> "$staging"
fi
if ! cmp -s -- "$staging" "$desktop"; then
    chmod 644 "$staging"
    mv -f -- "$staging" "$desktop"
fi

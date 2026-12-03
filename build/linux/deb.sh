#!/usr/bin/env bash
set -euo pipefail

# Reuse the validated, license-complete staging directory from release.sh.
source_dir=$(realpath -- "$1")
version=$2
output=$(realpath -m -- "$3")
[[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]
app_id=io.github.pavlith.milo.platform
temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
root=$temp/package

install -Dm755 "$source_dir/milo" "$root/usr/bin/milo"
install -Dm644 "$source_dir/$app_id.desktop" "$root/usr/share/applications/$app_id.desktop"
sed -i 's|^Exec=.*|Exec=/usr/bin/milo|; s|^TryExec=.*|TryExec=/usr/bin/milo|' "$root/usr/share/applications/$app_id.desktop"
install -Dm644 "$source_dir/icon.svg" "$root/usr/share/icons/hicolor/scalable/apps/$app_id.svg"
install -Dm644 "$source_dir/icon.png" "$root/usr/share/icons/hicolor/256x256/apps/$app_id.png"

doc=$root/usr/share/doc/milo
install -Dm644 "$source_dir/LICENSE" "$doc/copyright"
printf '\n' >> "$doc/copyright"
cat "$source_dir/NOTICES.md" >> "$doc/copyright"
install -Dm644 "$source_dir/CHANGELOG.md" "$doc/CHANGELOG.md"
install -Dm644 "$source_dir/INSTALL.md" "$doc/INSTALL.md"
cp -a "$source_dir/licenses" "$doc/licenses"

# Compute minimum shared-library versions on the build distribution, instead
# of guessing a libc floor. Keep the GTK/WebKit runtime dependencies explicit
# because dynamically loaded libraries may not appear in the ELF NEEDED list.
mkdir -p "$temp/debian" "$root/DEBIAN"
cat > "$temp/debian/control" <<'CONTROL'
Source: milo
Section: utils
Priority: optional
Maintainer: Milo contributors <pavlith@users.noreply.github.com>

Package: milo
Architecture: amd64
Description: Milo desktop platform
CONTROL
shlibs=$(cd "$temp" && dpkg-shlibdeps -O -e"$root/usr/bin/milo")
depends=$(printf '%s\n' "$shlibs" | sed -n 's/^shlibs:Depends=//p')
runtime='libgtk-4-1, libwebkitgtk-6.0-4, hicolor-icon-theme'
if [[ -n $depends ]]; then
    runtime="$depends, $runtime"
fi

cat > "$root/DEBIAN/control" <<CONTROL
Package: milo
Version: $version
Section: utils
Priority: optional
Architecture: amd64
Maintainer: Milo contributors <pavlith@users.noreply.github.com>
Installed-Size: $(du -sk "$root/usr" | cut -f1)
Depends: $runtime
Homepage: https://github.com/pavlith/milo
Description: Extensible desktop platform
 Milo is a Linux-first desktop workbench built with Go, Wails and Svelte.
CONTROL

# No maintainer scripts: use the distribution's normal desktop/icon triggers.
dpkg-deb --root-owner-group --build "$root" "$output"

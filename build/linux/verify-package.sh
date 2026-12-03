#!/usr/bin/env bash
set -euo pipefail

mode=${1:-quick}
case "$mode" in quick|full) ;; *) echo "Usage: $0 [quick|full]" >&2; exit 2 ;; esac
version=$(node -p 'require("./frontend/package.json").version')
archive="dist/release/milo-$version-linux-amd64.tar.gz"
deb="dist/release/milo_${version}_amd64.deb"
id=io.github.pavlith.milo.platform
(
    cd dist/release
    sha256sum -c "milo-$version-linux-amd64.tar.gz.sha256"
    sha256sum -c "milo_${version}_amd64.deb.sha256"
)
test "$(dpkg-deb -f "$deb" Package)" = milo
test "$(dpkg-deb -f "$deb" Version)" = "$version"
test "$(dpkg-deb -f "$deb" Architecture)" = amd64

temp=$(mktemp -d)
trap 'rm -rf -- "$temp"' EXIT
dpkg-deb -x "$deb" "$temp/deb"
cmp bin/milo "$temp/deb/usr/bin/milo"
desktop-file-validate "$temp/deb/usr/share/applications/$id.desktop"
test -s "$temp/deb/usr/share/icons/hicolor/scalable/apps/$id.svg"
test -s "$temp/deb/usr/share/icons/hicolor/256x256/apps/$id.png"
test -s "$temp/deb/usr/share/doc/milo/copyright"

(
    tar -xzf "$archive" -C "$temp"
    package="$temp/milo-$version-linux-amd64"
    test "$("$package/milo" --version)" = "Milo $version"
    export HOME="$temp/home"
    export XDG_DATA_HOME="$temp/data"
    mkdir -p "$HOME"
    "$package/install.sh"
    test "$("$HOME/.local/bin/milo" --version)" = "Milo $version"
    desktop-file-validate "$XDG_DATA_HOME/applications/$id.desktop"
    test -s "$XDG_DATA_HOME/icons/hicolor/scalable/apps/$id.svg"
    test -s "$XDG_DATA_HOME/icons/hicolor/256x256/apps/$id.png"
)

if [[ $mode == full ]]; then
    # Installing/removing packages is intentionally limited to disposable CI hosts.
    if [[ ${GITHUB_ACTIONS:-} != true || ${RUNNER_ENVIRONMENT:-} != github-hosted ]]; then
        echo "Full APT smoke requires a disposable GitHub-hosted runner; use quick locally." >&2
        exit 1
    fi
    if dpkg-query -W milo >/dev/null 2>&1 || [[ -e /usr/bin/milo ]]; then
        echo "Refusing to overwrite an existing system Milo installation." >&2
        exit 1
    fi
    trap 'sudo apt-get remove -y milo >/dev/null 2>&1 || true; rm -rf -- "$temp"' EXIT
    sudo apt-get install -y --no-install-recommends "./$deb"
    test "$(/usr/bin/milo --version)" = "Milo $version"
    cmp bin/milo /usr/bin/milo
    desktop-file-validate "/usr/share/applications/$id.desktop"
    test -s "/usr/share/icons/hicolor/scalable/apps/$id.svg"
    test -s "/usr/share/icons/hicolor/256x256/apps/$id.png"
    test -s /usr/share/doc/milo/copyright
    sudo apt-get remove -y milo
    test ! -e /usr/bin/milo
    trap 'rm -rf -- "$temp"' EXIT
fi
printf 'Linux package verification (%s) passed.\n' "$mode"

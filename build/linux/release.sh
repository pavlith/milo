#!/usr/bin/env bash
set -euo pipefail

binary=$1
version=$(node -p 'require("./frontend/package.json").version')
project_version=$(awk '/^project:$/ { project=1; next } /^[^ ]/ { project=0 } project && $1 == "version:" { print $2 }' wails.yaml)
if [[ ! $version =~ ^[0-9]+\.[0-9]+\.[0-9]+$ || $project_version != "$version" ||
    "$("$binary" --version)" != "Milo $version" ]]; then
    echo "Milo version metadata disagrees across the binary, frontend and Wails manifest" >&2
    exit 1
fi

build_info=$(go version -m "$binary")
if ! grep -Fxq $'\tbuild\tGOOS=linux' <<< "$build_info" ||
    ! grep -Fxq $'\tbuild\tGOARCH=amd64' <<< "$build_info" ||
    ! grep -Fxq $'\tbuild\t-tags=production' <<< "$build_info"; then
    echo "Release packaging requires a Linux amd64 production build" >&2
    exit 1
fi

output=dist/release
name=milo-"$version"-linux-amd64
mkdir -p "$output"
staging=$(mktemp -d "$output/.staging.XXXXXX")
trap 'rm -rf -- "$staging"' EXIT
package=$staging/$name

install -Dm755 "$binary" "$package/milo"
install -Dm755 build/linux/install.sh "$package/install.sh"
install -Dm644 desktop/icon.svg "$package/icon.svg"
install -Dm644 desktop/icon.png "$package/icon.png"
install -Dm644 build/linux/io.github.pavlith.milo.platform.desktop "$package/io.github.pavlith.milo.platform.desktop"
install -Dm644 build/linux/INSTALL.md "$package/INSTALL.md"
install -Dm644 CHANGELOG.md "$package/CHANGELOG.md"
install -Dm644 LICENSE "$package/LICENSE"
install -Dm644 build/linux/NOTICES.md "$package/NOTICES.md"
install -Dm644 frontend/dist/.vite/license.md "$package/licenses/frontend.md"
install -Dm644 build/linux/licenses/shadcn-svelte.txt "$package/licenses/shadcn-svelte.txt"
install -Dm644 build/linux/licenses/uiw.txt "$package/licenses/uiw.txt"
install -Dm644 frontend/node_modules/tailwindcss/LICENSE "$package/licenses/tailwindcss.txt"
install -Dm644 frontend/node_modules/tw-animate-css/LICENSE "$package/licenses/tw-animate-css.txt"
install -Dm644 "$(go env GOROOT)/LICENSE" "$package/licenses/go/LICENSE"
install -Dm644 "$(go env GOROOT)/PATENTS" "$package/licenses/go/PATENTS"

while read -r module; do
    if [[ $module == github.com/pavlith/milo/sdk/go ]]; then
        continue
    fi
    module_directory=$(go list -m -f '{{.Dir}}' "$module")
    install -Dm644 "$module_directory/LICENSE" "$package/licenses/go/$module/LICENSE"
    for extra in NOTICE PATENTS; do
        if [[ -f $module_directory/$extra ]]; then
            install -Dm644 "$module_directory/$extra" "$package/licenses/go/$module/$extra"
        fi
    done
done < <(awk '$1 == "dep" { print $2 }' <<< "$build_info")

archive=$name.tar.gz
deb=milo_${version}_amd64.deb
bash build/linux/deb.sh "$package" "$version" "$staging/$deb"
(
    cd "$staging"
    tar -czf "$archive" "$name"
    sha256sum "$archive" > "$archive.sha256"
    sha256sum "$deb" > "$deb.sha256"
)
mv -f -- "$staging/$archive" "$staging/$archive.sha256" "$staging/$deb" "$staging/$deb.sha256" "$output/"
printf '%s\n' "$output/$deb" "$output/$deb.sha256" "$output/$archive" "$output/$archive.sha256"

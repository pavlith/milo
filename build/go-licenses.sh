#!/usr/bin/env bash
set -euo pipefail

binary=$1
output=$2
go_root=$(go env GOROOT)
install -Dm644 "$go_root/LICENSE" "$output/LICENSE"
install -Dm644 "$go_root/PATENTS" "$output/PATENTS"

build_info=$(go version -m "$binary")
mapfile -t modules < <(awk '$1 == "dep" && $2 != "github.com/pavlith/milo/sdk/go" { print $2 }' <<< "$build_info")
if (( ${#modules[@]} )); then
    dependency_dirs=$(go list -m -f '{{printf "%s\t%s" .Path .Dir}}' "${modules[@]}")
    while IFS=$'\t' read -r module dir; do
        license=$dir/LICENSE
        if [[ ! -f $license && -f $dir/LICENSE.txt ]]; then
            license=$dir/LICENSE.txt
        fi
        install -Dm644 "$license" "$output/$module/LICENSE"
        for extra in NOTICE PATENTS; do
            if [[ -f $dir/$extra ]]; then
                install -Dm644 "$dir/$extra" "$output/$module/$extra"
            fi
        done
    done <<< "$dependency_dirs"
fi

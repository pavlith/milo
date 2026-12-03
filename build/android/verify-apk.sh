#!/usr/bin/env bash
set -euo pipefail
arch=${1:-arm64}
case "$arch" in arm64) abi=arm64-v8a ;; amd64) abi=x86_64 ;; *) echo "Unsupported Android architecture: $arch" >&2; exit 2 ;; esac
apk="bin/android/milo-$arch.apk"
test -s "$apk"
version=$(node -p 'require("./frontend/package.json").version')
output="dist/android/$arch"
mkdir -p "$output"
unzip -Z1 "$apk" > "$output/apk-contents.txt"
grep -Fx 'AndroidManifest.xml' "$output/apk-contents.txt"
grep -Fx 'classes.dex' "$output/apk-contents.txt"
grep -Fx "lib/$abi/libwails.so" "$output/apk-contents.txt"
aapt dump badging "$apk" > "$output/apk-badging.txt"
grep -F "package: name='io.github.pavlith.milo.platform'" "$output/apk-badging.txt"
grep -F "versionName='$version'" "$output/apk-badging.txt"
apksigner verify --verbose --print-certs "$apk" > "$output/apk-signature.txt"
name="milo-$version-android-$arch-debug.apk"
cp "$apk" "$output/$name"
(
    cd "$output"
    sha256sum "$name" > "$name.sha256"
    sha256sum -c "$name.sha256"
)
{
    echo "### Android test-signed APK"
    echo "Commit: $(git rev-parse HEAD)"
    echo "Package: io.github.pavlith.milo.platform"
    echo "Version: $version"
    echo "ABI: $abi"
    echo "Size: $(stat -c %s "$apk") bytes"
    echo "Signature and archive checks passed. Device smoke remains separate."
} > "$output/build-summary.md"
if [[ -n ${GITHUB_STEP_SUMMARY:-} ]]; then
    cat "$output/build-summary.md" >> "$GITHUB_STEP_SUMMARY"
fi

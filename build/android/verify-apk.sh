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
grep -E "^application-label:'Milo'$" "$output/apk-badging.txt"
# Measure the packaged native library (including the embedded frontend).
native_bytes=$(unzip -l "$apk" "lib/$abi/libwails.so" | awk -v file="lib/$abi/libwails.so" '$NF == file { print $1 }')
[[ "$native_bytes" =~ ^[1-9][0-9]*$ ]] || { echo "Invalid native library size" >&2; exit 1; }
apk_bytes=$(stat -c %s "$apk")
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
    echo "APK size: $apk_bytes bytes"
    echo "Native library size (uncompressed, includes embedded frontend): $native_bytes bytes"
    echo "Signature and archive checks passed. Device smoke remains separate."
} > "$output/build-summary.md"
# Keep exact bytes in the existing report artifact, not the APK download.
printf 'apk_bytes=%s\nnative_library_bytes=%s\n' "$apk_bytes" "$native_bytes" > "$output/apk-sizes.txt"
if [[ -n ${GITHUB_STEP_SUMMARY:-} ]]; then
    cat "$output/build-summary.md" >> "$GITHUB_STEP_SUMMARY"
fi

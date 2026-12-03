#!/usr/bin/env bash
# Wake production supports AAB, not APK. Convert the bundle without a device.
set -euo pipefail

arch=${1:-arm64}
case "$arch" in
  arm64) abi=arm64-v8a ;;
  amd64) abi=x86_64 ;;
  *) echo "Unsupported Android architecture: $arch" >&2; exit 2 ;;
esac

bundle=bin/milo.aab
test -s "$bundle" || { echo "Missing Wake Android bundle: $bundle" >&2; exit 1; }
for tool in java keytool curl unzip sha256sum; do
  command -v "$tool" >/dev/null || { echo "Missing tool: $tool" >&2; exit 1; }
done

mkdir -p bin/android
work=$(mktemp -d bin/android/.apk-build.XXXXXX)
trap 'rm -rf -- "$work"' EXIT
jar="$work/bundletool.jar"
# Pinned official Google GitHub release asset and its published SHA-256 digest.
curl --fail --silent --show-error --location --retry 3 \
  https://github.com/google/bundletool/releases/download/1.18.2/bundletool-all-1.18.2.jar \
  --output "$jar"
printf '%s  %s\n' 378b5434cd1378bef6b2bc527b8c7f0ff2584b273830335bce54d6d0813c8584 "$jar" | sha256sum -c -

# Standard Android test key. Reuse an existing local key; never replace it.
# Hosted CI runners may have a different debug key on each run.
key="$HOME/.android/debug.keystore"
if [[ ! -f "$key" ]]; then
  (
    umask 077
    mkdir -p "$(dirname "$key")"
    keytool -genkeypair -keystore "$key" -storepass android -keypass android \
      -alias androiddebugkey -keyalg RSA -keysize 2048 -validity 10000 \
      -dname "CN=Android Debug,O=Android,C=US"
  )
fi

java -jar "$jar" build-apks \
  --bundle="$bundle" --output="$work/milo.apks" --mode=universal \
  --ks="$key" --ks-key-alias=androiddebugkey \
  --ks-pass=pass:android --key-pass=pass:android
unzip -p "$work/milo.apks" universal.apk > "$work/milo.apk"
test -s "$work/milo.apk"
unzip -Z1 "$work/milo.apk" > "$work/contents.txt"
grep -Fx "lib/$abi/libwails.so" "$work/contents.txt"
mv -f "$work/milo.apk" "bin/android/milo-$arch.apk"
printf 'Installable test APK: %s\n' "bin/android/milo-$arch.apk"

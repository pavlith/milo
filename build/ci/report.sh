#!/usr/bin/env bash
set -euo pipefail
platform=$1
case "$platform" in linux-amd64|android-arm64|android-amd64) ;; *) exit 2 ;; esac
dir="dist/reports/$platform"
mkdir -p "$dir"
{
    echo "### Build / $platform"
    echo "Commit: $(git rev-parse HEAD)"
    echo "Version: $(node -p 'require("./frontend/package.json").version')"
    go version
    node --version
    pnpm --version
    task --version
    wails3 version
} > "$dir/build-summary.md"
if [[ $platform == linux-amd64 ]]; then
    node tools/perf.mjs > "$dir/performance.json"
else
    java -version >> "$dir/build-summary.md" 2>&1
    printf 'Android NDK: %s\n' "${ANDROID_NDK_VERSION:-not specified}" >> "$dir/build-summary.md"
fi
if [[ -n ${GITHUB_STEP_SUMMARY:-} ]]; then cat "$dir/build-summary.md" >> "$GITHUB_STEP_SUMMARY"; fi

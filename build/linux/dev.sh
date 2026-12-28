#!/usr/bin/env bash
set -euo pipefail

# Wake checks the actual bind and owns the Vite process group. Report any
# listeners visible before that check, without interfering with them.
if command -v ss >/dev/null 2>&1; then
    listeners=$(ss -H -ltnp 'sport = :9245' 2>/dev/null || true)
    if [[ -n $listeners ]]; then
        printf 'Existing TCP listeners on frontend port 9245 (process/PID when available):\n%s\n' "$listeners" >&2
    fi
fi

if [[ ${1:-} != --pages ]]; then
    exec wails3 dev
fi

MILO_DEV_PLUGIN_PACKAGES=$(mktemp -d)
export MILO_DEV_PLUGIN_PACKAGES
trap 'rm -rf -- "$MILO_DEV_PLUGIN_PACKAGES"' EXIT

pnpm install --frozen-lockfile
task pages:package
cp -R -- plugins/pages/dist/package "$MILO_DEV_PLUGIN_PACKAGES/pages"

wails3 dev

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

exec wails3 dev

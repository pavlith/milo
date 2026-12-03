#!/usr/bin/env bash
set -euo pipefail
version=$(node -p 'require("./examples/hello-world/manifest.json").version')
mkdir -p dist/hello-world
tar -czf "dist/hello-world/milo-hello-world-$version-linux-amd64.tar.gz" -C examples/hello-world/dist package

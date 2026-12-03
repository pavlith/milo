#!/usr/bin/env bash
set -euo pipefail
version=$(node -p 'require("./extensions/examples/hello-world/manifest.json").version')
mkdir -p dist/hello-world
tar -czf "dist/hello-world/milo-hello-world-$version-linux-amd64.tar.gz" -C extensions/examples/hello-world/dist package

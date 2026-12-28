# CI/CD

## Workflow naming and scope

| Workflow | File | Purpose |
| --- | --- | --- |
| CI / Linux | [ci-linux.yml](../.github/workflows/ci-linux.yml) | Core, Workbench, SDK and Linux packages |
| CI / Android | [ci-android.yml](../.github/workflows/ci-android.yml) | Manual-only experimental test-signed arm64 APK |
| Release / Linux | [release-linux.yml](../.github/workflows/release-linux.yml) | Full Linux CI reused for manual builds or tagged publication |

Ubuntu 24.04 amd64 is the build runner. [Setup toolchain](../.github/actions/setup-toolchain/action.yml) centralizes the Go/Node/pnpm caches, native host libraries, Task and Wails. Version sources are .go-version, .node-version, package.json, go.mod and the shared action. The Android workflow keeps Java and SDK/NDK installation platform-specific. The pnpm cache uses the root workspace lockfile. Linux verification runs `task deps` before checks and builds, then `task plugins:package` reuses the installed workspace for all five plugins. Wails retains its configured frontend installation step for standalone host builds. `task build` bypasses Wake's frontend-only cache because the Desktop frontend also consumes workspace packages and plugin sources. Individual plugin build/package tasks require existing workspace dependencies. Separate runners still install their own toolchains; centralizing setup removes configuration duplication, not runner startup time.

## Verification policy

| Check | Quick | Full |
| --- | --- | --- |
| Linux host, frontend, SDK tests/checks and binding drift | Yes | Yes |
| IDE checks, unit tests, standalone build, isolated tarball smoke and Chromium scenarios | Yes | Yes |
| Linux production build, DEB and tar.gz | Yes | Yes |
| Package extraction, checksum, metadata, icon/desktop checks and isolated portable install | Yes | Yes |
| Host and SDK race tests | No | Yes |
| APT installation/removal of system package on disposable hosted CI | No | Yes |

Android development is frozen. The Android workflow runs its full suite on manual dispatch.

Quick: dev pushes and PRs targeting dev. Full: main pushes, PRs targeting main, manual CI dispatch and Linux release calls. Pushes limited to docs/ or root README are ignored; PR workflows always run, including documentation-only PRs, so future required PR checks can receive a result. Branch protection is not configured by these files. New runs cancel older runs of the same CI/ref group.

The Linux path uses a frozen catalog-backed pnpm install, SDK wire and budget regressions, frontend package and localization tests, and SQLite baseline and integrity tests. It regenerates Wails bindings and compares them with the committed files. The Go module version selects the Wails CLI, while frontend tests check the runtime version against the same module. Android CI stays available through manual dispatch.

Local desktop reproduction uses `task ci:linux` and `task linux:verify-package`. Full system package installation is deliberately restricted to disposable GitHub-hosted runners to avoid modifying a developer installation; local race checks use `task ci:race`. The development commands remain available.

## Artifact convention

| GitHub artifact | Files |
| --- | --- |
| milo-linux-amd64 | milo_VERSION_amd64.deb, milo-VERSION-linux-amd64.tar.gz and checksums |
| milo-android-arm64-debug | milo-VERSION-android-arm64-debug.apk and checksum |
| milo-build-report-linux-amd64 | build-summary.md and performance.json |
| milo-build-report-android-arm64 | toolchain summary, performance.json, APK contents, badging, signature and byte-size reports |

GitHub artifact container names remain stable across versions; the contained packages include the product or plugin version. Retention is 14 days. Android debug identifies test signing; it is not a public release. Signing keys can differ between runners.

Linux release publication requires a matching semantic version tag on a commit reachable from main, full Linux CI and verified checksums. Only the publish job has write permission. Manual builds do not publish. No Android release publication is enabled.

CI is headless. Desktop icon matching, X11/Wayland and Android device smoke are separate checks. Runtime startup, CPU and memory cannot be inferred from build-size reports. Timing improvements must be measured from completed comparable runs.

# CI/CD

## Workflow naming and scope

| Workflow | File | Purpose |
| --- | --- | --- |
| CI / Linux | [ci-linux.yml](../.github/workflows/ci-linux.yml) | Core, Workbench, SDK, Hello World and Linux packages |
| CI / Android | [ci-android.yml](../.github/workflows/ci-android.yml) | Experimental test-signed arm64 APK |
| Release / Linux | [release-linux.yml](../.github/workflows/release-linux.yml) | Full Linux CI reused for manual builds or tagged publication |

Ubuntu 24.04 amd64 is the build runner. [Setup toolchain](../.github/actions/setup-toolchain/action.yml) centralizes the Go/Node/pnpm caches, native host libraries, Task and Wails. Version sources are .go-version, .node-version, package.json, go.mod and the shared action. The Android workflow keeps Java and SDK/NDK installation platform-specific. The pnpm cache uses the root workspace lockfile. Separate runners still install their own toolchains; centralizing setup removes configuration duplication, not runner startup time.

## Verification policy

| Check | Quick | Full |
| --- | --- | --- |
| Linux host, frontend, SDK tests/checks and binding drift | Yes | Yes |
| Linux production build, Hello World, DEB and tar.gz | Yes | Yes |
| Package extraction, checksum, metadata, icon/desktop checks and isolated portable install | Yes | Yes |
| Host and SDK race tests | No | Yes |
| APT installation/removal of system package on disposable hosted CI | No | Yes |
| Android frontend check and tests, mobile/extension/system Go tests, AAB/APK, signature and metadata verification | Yes | Yes |
| Android doctor and build plan | No | Yes |

Quick: dev pushes and PRs targeting dev. Full: main pushes, PRs targeting main, manual CI dispatch and Linux release calls. Pushes limited to docs/ or root README are ignored; PR workflows always run, including documentation-only PRs, so future required PR checks can receive a result. Branch protection is not configured by these files. New runs cancel older runs of the same CI/ref group.

Local reproduction uses `task ci:linux`, `task ci:android ARCH=arm64`, `task android:verify ARCH=arm64`, and `task linux:verify-package`. Full system package installation is deliberately restricted to disposable GitHub-hosted runners to avoid modifying a developer installation; local race checks use `task ci:race`. The old development commands remain available.

## Artifact convention

| GitHub artifact | Files |
| --- | --- |
| milo-linux-amd64 | milo_VERSION_amd64.deb, milo-VERSION-linux-amd64.tar.gz and checksums |
| milo-android-arm64-debug | milo-VERSION-android-arm64-debug.apk and checksum |
| milo-hello-world-linux-amd64 | milo-hello-world-EXTENSION_VERSION-linux-amd64.tar.gz |
| milo-build-report-linux-amd64 | build-summary.md and performance.json |
| milo-build-report-android-arm64 | toolchain summary, performance.json, APK contents, badging, signature and byte-size reports |

GitHub artifact container names remain stable across versions; the contained packages include the product or extension version. Retention is 14 days. Android debug identifies test signing; it is not a public release. Signing keys can differ between runners.

Linux release publication requires a matching semantic version tag on a commit reachable from main, full Linux CI and verified checksums. Only the publish job has write permission. Manual builds do not publish. No Android release publication is enabled.

CI is headless. Desktop icon matching, X11/Wayland and Android device smoke are separate checks. Runtime startup, CPU and memory cannot be inferred from build-size reports. Timing improvements must be measured from completed comparable runs.

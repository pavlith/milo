# Milo Mobile Foundation

## M01 — Android Bootstrap & APK Proof of Concept

Status: Completed for the M01 ARM64 proof of concept (2026-12-03). Android and
Linux CI passed and the owner confirmed all seven phone smoke checklist items.
Linux remains the supported release target; Android public distribution is
outside M01.

The existing Wails `v3.2.0-nightly.20261123` pin is unchanged. Android uses
Wake, the existing Svelte/Vite frontend and Carbon-inspired shadcn components.
The root Android host registers only a small diagnostic Go service. The desktop
host and its module graph are not started on Android. The frontend mounts the
diagnostic screen rather than the desktop Workbench. The Android assets are
embedded in the Go library, including development APKs; no external web server
or Vite session is required.

## Prerequisites

Follow the pinned Wails [Android guide](https://github.com/wailsapp/wails/blob/v3.2.0-nightly.20261123/v3/ANDROID.md).
Install Go and Node/pnpm as in the main README, Go Task, the matching Wails
CLI, JDK 21, Android command-line tools, platform-tools, Android SDK 36,
build-tools 36.0.0 and NDK 29.0.14206865. APK conversion also requires
bash, curl, unzip, sha256sum and the JDK keytool. Gradle is managed by the Wails
Android build. Set `ANDROID_HOME` (or `ANDROID_SDK_ROOT`) and, if needed,
`JAVA_HOME` and `ANDROID_NDK_HOME`. Ensure adb and sdkmanager are on PATH.

Example SDK package installation after setting up the command-line tools:

```sh
sdkmanager "platform-tools" "platforms;android-36" "build-tools;36.0.0" "ndk;29.0.14206865"
sdkmanager --licenses
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0-nightly.20261123
task deps
task android:doctor
```

Install an emulator and appropriate system image separately if no physical
Android device is available. USB debugging must be authorized on a phone.

## Build and deploy

```sh
task android:plan
task android:build
task android:build ARCH=amd64
task android:devices
task android:run -- --device SERIAL
# Alternatively, install a specific APK printed by the build:
task android:install -- --apk /absolute/path/to/milo.apk --device SERIAL
task android:logs -- -s SERIAL
```

The default build target is android/arm64 (arm64-v8a); android/amd64 is the
x86_64 emulator target. The pinned Wake release rejects production APK
requests: production Android builds produce AAB, while APK is available in
the device run/deployment flow.

`task android:plan` previews the AAB plan. `task android:bundle` builds
`bin/milo.aab`. `task android:build` invokes that task and then converts the
bundle into `bin/android/milo-arm64.apk` (or `milo-amd64.apk`) using Google's
[Bundletool 1.18.2](https://github.com/google/bundletool/releases/tag/1.18.2).
The script verifies the downloaded JAR against the pinned release SHA-256,
uses universal APK mode and signs with the standard local Android debug key.
No emulator or attached phone is needed for the build. The intermediate AAB
is replaced on each architecture build; the APKs have distinct filenames.

The separate `task android:run` still uses Wails' native development APK flow
for a connected device. Use `--emulator AVD_NAME` instead of `--device SERIAL`
for an AVD.

## Continuous integration

The independent [CI / Android workflow](../.github/workflows/ci-android.yml)
uses the shared toolchain, JDK 21, SDK 36, build-tools 36.0.0 and NDK
29.0.14206865. Quick mode runs on dev changes and PRs to dev; full mode on
main changes, PRs to main and manual dispatch adds doctor and plan checks.
Documentation-only pushes are skipped; PRs still run.

`task ci:android ARCH=arm64` builds and verifies the test-signed APK.
`task android:verify ARCH=arm64` checks an existing APK and stages
`dist/android/arm64/milo-<version>-android-arm64-debug.apk` and checksum.
The `milo-android-arm64-debug` artifact contains the APK and checksum;
`milo-build-report-android-arm64` contains inspection reports. Both are
retained for 14 days. The local binary path in bin/android is unchanged.

The debug suffix denotes test signing, not a Play Store release or a
different native build mode. Debug keys may vary between runners, so a
later build may require uninstalling the previous test APK (which deletes
its local data). No signing credentials are stored in the repository.

Linux and Android CI remain independent. Android CI does not start an
emulator and cannot establish that the UI, Go bridge or events work on-device.
See [CI documentation](CI.md) for the workflow and package policy. The first
successful CI execution and owner phone smoke are recorded with [M01](stages/mobile/bootstrap.md#verification).

## Scope and known limitations

Android is experimental in the pinned Wails release. The Android adapter
uses the isolated Go diagnostic service to verify the runtime, private
storage and correlated event delivery. [Platform capabilities](stages/mobile/platform-abstraction.md) The current desktop extension host supervises
Linux subprocesses; this is deliberately not started on Android. Installed
extensions, Mail, Contacts, Calendar, background sync, push, iOS and store
publishing are outside M01. A bundled mobile extension model is a later design
decision; no Android executable-loading workaround is implemented.

See the [M01 device smoke checklist](stages/mobile/bootstrap.md#device-smoke-checklist) and [M02 shared runtime stages](stages/mobile/shared-workbench.md) for acceptance and verification.

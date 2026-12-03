# Milo Mobile Foundation

Android opens the Mobile Workbench with Home, Search and Settings. Home
shows the runtime connection and registered resources. Runtime diagnostics
opens from Home, Settings or Search and includes the Go connection, version,
platform, architecture, private storage and correlated event test. Theme
mode is stored in the Android WebView profile. [Design system](stages/mobile/design-system.md) · [Navigation and verification](stages/mobile/mobile-workbench.md)

Android uses Wails `v3.2.0-nightly.20261123`, Wake and the same embedded
Svelte/Vite frontend as Desktop. The Android Go host registers the isolated
diagnostic service. The M01 proof of concept passed ARM64 CI and the owner's
phone smoke. Linux remains the supported release platform. [M01 acceptance](stages/mobile/bootstrap.md#verification)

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

Android is experimental in the pinned Wails release. The App Bar Back
control handles resource close protection. System Back remains with the
host. Physical verification of M02–M05 on the Workbench APK is pending.
See the [current device checks](stages/mobile/mobile-workbench.md#verification)
and the [M01 checklist](stages/mobile/bootstrap.md#device-smoke-checklist) for
the native service checks.

M06 covers system module mobile UI and M07 covers the Android extension
runtime. The Linux subprocess host runs on Desktop. Background sync, push,
iOS and store publishing remain outside the current Android build.

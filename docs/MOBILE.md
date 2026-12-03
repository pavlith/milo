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
successful CI execution and owner phone smoke are recorded below.

## Device smoke checklist

- Build the APK and inspect it with apkanalyzer or unzip; confirm the expected
  native ABI and embedded frontend; verify the signature with apksigner.
- Install and start with no Vite server running.
- Verify that Mobile Foundation is displayed, not the desktop Workbench.
- Press Test Go connection. Confirm real Android OS, architecture, application
  version and a successful private storage create/write/read/delete probe.
- Press Test Go event. The status must change to Received only after the
  matching correlation ID returns through the native Wails event bus.
- Switch between light and dark themes. Check portrait/landscape, insets,
  scrolling, and absence of fatal startup errors.
- Run the existing Linux build and frontend checks; ensure the desktop shell,
  system modules and extensions are unaffected.

## Scope and known limitations

Android is experimental in the pinned Wails release. The diagnostic uses
Wails Call.ByName and a correlated event; the final shared service binding
contract is deferred to M02–M03. The current desktop extension host supervises
Linux subprocesses; this is deliberately not started on Android. Installed
extensions, Mail, Contacts, Calendar, background sync, push, iOS and store
publishing are outside M01. A bundled mobile extension model is a later design
decision; no Android executable-loading workaround is implemented.

## Verification

The source implementation was based on the pinned Wails mobile example,
Android guide, Wake CLI definitions and the official Mobile.StoragePath
interface. Three isolated Go tests passed on Linux/amd64 with Go 1.23.2: private file
round trip and cleanup, invalid/unavailable storage, and event callback with
correlation validation. The two tested files were byte-identical to their Git
blobs (verified by git hash-object). This tests the dependency-free diagnostic
service, not the pinned Go 1.26 module build or native Wails event delivery.

### M01 acceptance — 2026-12-03

Commit [5e8dfe5](https://github.com/pavlith/milo/commit/5e8dfe5c80d507ac6ae6ff9adf3d022061fac814)
passed both [Android CI #47057512800](https://github.com/pavlith/milo/actions/runs/47057512800)
and [Linux CI #47057512794](https://github.com/pavlith/milo/actions/runs/47057512794).
Android CI passed prerequisites, frontend checks, Go diagnostic tests, Wake AAB
build, Bundletool APK conversion, package/version/ABI/signature/checksum
validation and artifact upload. The artifact `milo-android-arm64` was
8,414,722 bytes (archive size).

The owner confirmed all seven interactive phone smoke checklist items:
APK install, launch without crash, Mobile Foundation screen, Go connection
Connected, private storage Verified, Go event Received, light/dark theme switch.
This is owner-reported physical-device verification; the device model, Android
version, rotation/inset checks and logcat output were not supplied. No
independent device run or broader compatibility claim is made. The x86_64
emulator target and store signing remain unverified. M01's bounded ARM64 proof
of concept is accepted.


## M02 — Shared Workbench Runtime

M02.1 extracts the registry graph into `workbench/shared/runtime.ts` and
uses it from both the desktop shell and Android diagnostics. Android's
three controls now dispatch through owner-scoped actions with their original
native probe/event and theme implementations. The desktop workspace storage,
focus/keyboard management and native services remain unchanged. Unit tests
cover registry identity, editor registration before workspace restoration,
and independent shell ownership and cleanup.

This is the first M02 increment, not a mobile navigation implementation.
CI and repeat phone smoke on the new build are required before M02.1 is
accepted. The completed M01 acceptance applies to commit 5e8dfe5.


### M02.2 — Contribution and Runtime Lifecycle

M02.1 passed [Linux CI](https://github.com/pavlith/milo/actions/runs/47060116460)
and [Android CI](https://github.com/pavlith/milo/actions/runs/47060116499)
on 8949e87. Phone regression on the M02 build has not been reported.
M02.2 adds a shared terminal lifetime for both shells, removes their duplicated
teardown wiring, aborts registered actions/search providers at unmount,
and releases editor sessions without weakening normal guarded owner removal.
New regression tests cover disposal order, dirty-editor cancellation, and
in-flight action cancellation. Android pause/resume and native back
navigation remain later work. M02.2 passed [Linux CI](https://github.com/pavlith/milo/actions/runs/47062131777) and [Android CI](https://github.com/pavlith/milo/actions/runs/47062131775) on 52cc2c0. Native regression is pending.


### M02.3 — Shared Search and Navigation

Android diagnostics now include inline search for the registered diagnostic
commands and a read-only Runtime details resource. Search results dispatch
through the existing owner-validated ActionRegistry. Opening and focusing
resources uses shared editor navigation; Desktop keeps its original focus
adapter and command-center history. The details screen is rendered through the
EditorRegistry, with an explicit Back to diagnostics control. This is a
technical proof, not the final mobile Workbench design. M02.4 will verify
parity and regressions, including phone smoke. No native Android Back or
system module migration is included.

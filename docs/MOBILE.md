# Milo Mobile Foundation

Android development is frozen until the project owner resumes it. Linux Desktop is the active platform. These instructions describe the preserved implementation and the manual Android workflow. [CI policy](CI.md#verification-policy)

Android opens the Mobile Workbench with Home, Search and Settings. Home
shows the Go runtime connection, unread notifications, active tasks and
registered resources. Tap Notifications or Tasks on Home, or open Output
from Settings. Search includes system actions, preferences and native task
history. Settings also links to Plugins, About Milo and Runtime diagnostics.
[Design system](stages/mobile/design-system.md) · [Navigation](stages/mobile/mobile-workbench.md)

Android uses Wails `v3.2.0-nightly.20261123`, Wake and the shared Svelte/Vite
frontend. The host starts Settings, Logger, Notify, Task, Action and Search
alongside bundled Plugins and Runtime diagnostics. Go stores preferences, including theme, in
app-private storage. Linux remains the supported release platform.
[System modules and verification](stages/mobile/system-modules.md) · [M01 acceptance](stages/mobile/bootstrap.md#verification)

The [Android bundle catalog](../mobile/bundled/) registers the compiled Go backends. The [mobile Workbench catalog](../frontend/src/lib/workbench/mobile/plugins.ts) registers destinations, editors and settings for active bundles. Its shared surface adapter binds calls to the current session, uses the Workbench locale, and cancels pending requests when the surface closes. Mail integrates with Android secure storage through its native adapter.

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
The Android Taskfile build refreshes the Wake frontend output on each run
because trusted bundles import UI sources from `plugins/` and `examples/`.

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

Android is experimental in the pinned Wails release. The App Bar Back control
handles resource close protection, including dirty editors. Android handles
system Back. The app keeps the Go graph across Activity recreation, and the
Workbench reconnects to active plugins and revisioned services. Output
can copy visible records to the clipboard. The trusted Workbench exposes
bounded document selection and reports native capabilities according to
the host and WebView. [Capabilities and device verification](stages/mobile/native-integration.md)

The APK includes Mail, Contacts, Drive and My Tasks. Open **Settings → Plugins** to activate each bundle. Contacts has a mobile directory with filters and groups, full-screen details and editing, and touch action sheets. The bundle shares the Contacts data client, editor and translations with Linux. Mail and Contacts can exchange recipient data when both are active through the same capabilities used on Linux. [Contacts](stages/plugins/contact.md) · [Drive and My Tasks](stages/plugins/drive-tasks.md) · [Plugin runtime](stages/mobile/plugin-runtime.md)

Notifications use the in-app inbox and toasts. Push, background sync, iOS
and store publishing are outside the current Android build.

## Android Core acceptance

Use the [Android Core 0.0.1 package and device checklist](stages/mobile/android-core.md) for final test delivery. [M09 measurements](stages/mobile/performance-verification.md) distinguish build sizes, automated regression evidence and unmeasured native runtime metrics.

The pinned Wake generator leaves the default Android application label in its resource template. `android.manifest` selects the repository-owned [Android manifest](../build/android/AndroidManifest.xml), based on the pinned Wails manifest with only the application label changed to Milo. Package verification still requires the correct label, application ID, version, ABI and signature. Reconcile this small replacement with upstream when changing the Wails pin.

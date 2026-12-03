# M01 — Android Bootstrap & APK Proof of Concept

[Roadmap](../../ROADMAP.md) · [Mobile development](../../MOBILE.md)

## Acceptance criteria

M01 requires a successful APK build, a device or emulator smoke, a genuine
Go binding and correlated event, private storage verification and an unchanged
Linux build. See [MOBILE.md](../../MOBILE.md) for commands and remaining checks.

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

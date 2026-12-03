# M10 — Android Core 0.0.1

[Roadmap](../../ROADMAP.md) · [Mobile build workflow](../../MOBILE.md) · [Performance verification](performance-verification.md)

Android Core 0.0.1 is an experimental test-signed build, not a Play Store release. Linux remains the supported release platform. The Workbench uses the shared runtime, platform adapters, six system services and the trusted bundled extension host. Hello World and the Stage 11.1 read-only Mail fixture are available as arm64 bundles.

## Package

- Product: Milo; application ID: `io.github.pavlith.milo.platform`; version: `0.0.1`.
- Primary architecture: arm64-v8a; x86_64 remains an optional emulator build target.
- The existing Wake AAB → Bundletool → APK pipeline remains authoritative. No production signing, release tag or new publishing workflow is introduced.
- `task android:build ARCH=arm64` builds an APK; `task android:verify ARCH=arm64` validates and stages it under `dist/android/arm64/`.
- CI publishes `milo-android-arm64-debug` containing the versioned APK and SHA-256, with inspection reports separately.
- Debug signing keys can differ between runners. Do not uninstall a previous APK to work around a signature mismatch without backing up needed data: uninstall deletes the app profile.

The first M09–M10 Android run (`f0da3f2`) passed all 115 frontend tests and built the AAB and APK. Its badging report showed the default `Wails App` label. The repository-owned `android.manifest` replacement now sets the `Milo` label and retains the Wake Activity, provider, service and permissions. Commit `e9e94a6` passed the arm64 APK workflow with the strict label check and bundled Mail Inbox. [Android CI](https://github.com/pavlith/milo/actions/runs/47111625310)

## Device acceptance

Use the final APK and an isolated test profile. Record commit, APK checksum, device/emulator model, Android and WebView versions, and each actual pass/failure. Verify the checksum before installation and use the explicit device selector if more than one device is attached.

```sh
task android:devices
task android:install -- --apk /absolute/path/to/milo-0.0.1-android-arm64-debug.apk --device SERIAL
task android:logs -- -s SERIAL
```

- [ ] Cold launch: Home, Go runtime connected, version/ABI, private storage probe and correlated Go event.
- [ ] Search, Settings and resources: open/return using App Bar, theme and preference changes/resets, relaunch persistence. Check guarded editor close where a dirty editor is available.
- [ ] System modules: real notification read/dismiss/actions and no replay after resume; Tasks cancellation targets the selected run; native Search results; Output filters, clear and clipboard read-back.
- [ ] Hello World: activate in Settings → Extensions; open resource, invoke greeting and Search, check log and notification, start/cancel a demo task, deactivate and confirm owned contributions disappear. Reactivate and verify private data retention. Process restart leaves bundles inactive by design.
- [ ] Activity: background/resume, rotate and recreate the Activity. Confirm one Go module graph, restored active contributions, fresh snapshots, no duplicate presentation subscriptions or stale results.
- [ ] Native capabilities: document selection/cancellation and bounded reading with a trusted development fixture, network status, conditional export/share where available. No fake production actions are needed.
- [ ] UI: narrow portrait, landscape, safe areas, input keyboard, screen reader focus, reduced motion and responsive touch targets.
- [ ] Record representative cold startup, idle PSS/CPU and navigation response if device tooling is available. Use a comparable profile and repeat the same workload.

See [M06 device notes](system-modules.md#device-checks) for details about theme migration and trusted producers. Preserve the App Bar Back control; the pinned Wails host does not expose a system Back interception hook. OS notifications are unsupported, file export and sharing depend on WebView capabilities, and push/background synchronization are out of scope.

### Local emulator smoke on 2026-12-03

Wake and Bundletool produced a test-signed arm64 APK from the local `dev` worktree based on `e9e94a6`. Package verification passed for the `Milo` label, version `0.0.1`, ABI, signature and SHA-256 `11e179988f99d1ccf59c40c07494cc104d399231c2a3103e6ced9e74695ceedb`.

Installed the same APK as `arm64-v8a` on an isolated Android 16 Google APIs emulator (`sdk_gphone64_x86_64`, Android WebView `133.0.6943.137`). Cold launch reached Home. Runtime diagnostics confirmed the ARM64 Go runtime, private storage and a correlated Go event. At 320 × 640 the Workbench controls cleared both system bars, and status icons were visible in Light and Dark modes. The Mail resource stayed open on rotation to landscape, with its Back button clear of the status bar.

The wider acceptance checklist and physical-phone verification remain open.

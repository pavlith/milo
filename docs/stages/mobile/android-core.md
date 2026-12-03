# M10 — Android Core 0.0.1

[Roadmap](../../ROADMAP.md) · [Mobile build workflow](../../MOBILE.md) · [Performance verification](performance-verification.md)

Android Core 0.0.1 is an experimental test-signed build, not a Play Store release. Linux remains the supported release platform. The Workbench uses the shared runtime, platform adapters, six system services and the trusted bundled extension host. Hello World is the first bundled example; Mail is future work.

## Package

- Product: Milo; application ID: `io.github.pavlith.milo.platform`; version: `0.0.1`.
- Primary architecture: arm64-v8a; x86_64 remains an optional emulator build target.
- The existing Wake AAB → Bundletool → APK pipeline remains authoritative. No production signing, release tag or new publishing workflow is introduced.
- `task android:build ARCH=arm64` builds an APK; `task android:verify ARCH=arm64` validates and stages it under `dist/android/arm64/`.
- CI publishes `milo-android-arm64-debug` containing the versioned APK and SHA-256, with inspection reports separately.
- Debug signing keys can differ between runners. Do not uninstall a previous APK to work around a signature mismatch without backing up needed data: uninstall deletes the app profile.

The [last verified baseline APK](https://github.com/pavlith/milo/actions/runs/47083897092/artifacts/15708825333) was built from `4ac2062`. The first M09–M10 Android run (`f0da3f2`) passed all 115 frontend tests and built the AAB and APK, but failed the added `Milo` label assertion. The previous APK badging report confirms that the pinned Wake generator left the default label `Wails App` despite the configured display name. The repository-owned Android manifest now uses the supported `android.manifest` replacement with the same upstream Activity, provider, service and permissions, changing only the label. The strict APK label check remains in place. Corrected package CI remains pending. No new release or device acceptance is claimed until evidence is recorded.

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

Native acceptance remains pending. The development environment did not provide ADB, a device or emulator. Successful CI is package and automated-test evidence only.

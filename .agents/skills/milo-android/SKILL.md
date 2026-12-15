---
name: milo-android
description: Use for the native Android host, capabilities, mobile Workbench navigation and layout, or the Wails Wake APK and device workflow.
---

# Milo Android

Android development is frozen until the owner resumes it. This skill documents the preserved implementation and manual delivery path.

Use [the Android host](../../../host_android.go), [diagnostic service](../../../mobile/), and [mobile Workbench](../../../frontend/src/lib/workbench/mobile/) as the entry points. [Mobile development](../../../docs/MOBILE.md) · [Platform boundaries](../../../docs/ARCHITECTURE.md#platform-boundaries)

- Reuse the [shared Workbench runtime](../../../pkgs/workbench/src/runtime/shared/) for registration, navigation, search and lifetime. Register compiled backends in [the Android bundle catalog](../../../mobile/bundled/) and bundled UI in [the Android UI composition root](../../../frontend/src/composition/android-plugins.ts). Keep platform adapters close to the host and preserve one shared frontend and shared business logic. Follow the current capability checks and private storage and correlated event patterns when adapting native behavior.
- Follow the mobile shell's navigation and theme patterns. Preserve touch targets, viewport insets, orientation and scroll behavior. Use existing runtime actions and editor registrations for mobile destinations.
- [Wails build configuration](../../../wails.yaml) and [Android scripts](../../../build/android/) drive Wake AAB build and test-signed APK conversion. Use `task android:plan ARCH=arm64` for build changes. When an APK is required, use `task android:build`, `task android:verify`, and `task android:install -- --apk PATH`. Use `task android:devices` and `task android:logs -- -s SERIAL` for target selection and diagnostics.
- Begin with `task ai:check` or run the relevant `go test ./mobile`, `task frontend:check`, and `task frontend:test`. Reserve APK builds and device smoke for native changes and acceptance that need them. Record the observed device result separately from host checks.
- Use the shared Settings language and the trusted mobile Workbench locale store. Embed the plugin dictionaries used by its Linux package. Keep destination IDs independent of translated labels.

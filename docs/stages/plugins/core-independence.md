# A09 Core independence and plugin architecture

## Audit

| Area | Finding | Resolution |
| --- | --- | --- |
| Plugins service | Mail and Contacts grants contained fixed provider IDs and operation names. The host validated email, assigned draft IDs, transformed recipient records and built editor routes. | Provider-owned Go handlers implement the recipient and draft contracts. The host checks grants, leases, declared actions and wire limits. |
| Workbench and SDK | The isolated bridge and trusted mobile adapter exposed Mail/Contacts calls. Desktop export required Drive's ID, file ID, version and backend handler names. | Both Workbenches use versioned integrations. Desktop export accepts a manifest-declared file source scoped to its requesting editor. |
| Android UI | The Mobile Workbench catalog imported first-party Svelte components directly and assigned their destination ordering, icons and header targets. | Each plugin owns its mobile declaration and lazy loaders. The Android composition roots register the trusted Go and UI bundles. |
| Packages and terminology | Extensions and Plugins named the same feature. The old name reached modules, commands, events, settings labels, package exports and profile paths. | Use Plugin for the package and Module for built-in functionality. Move the complete profile tree at startup and retain API v1 wire compatibility. |
| Enforcement | Existing checks covered imports and package dependencies. They allowed domain IDs and specialized calls within generic modules. | Derive domain IDs from manifests, check universal source and bridge contracts, and allow concrete dependencies only at named composition roots and integration fixtures. |

The audit covered Core, services, frontend, shared packages, SDKs, standalone plugin and example packages, Android host and bundles, packaging, AI tools, docs, workflows and skills. The existing CI workflows continue to validate the same Linux and Android deliverables.

## Ownership

- `core/` manages platform-neutral lifecycle. `services/plugins/` owns installation, activation, capability resolution and export authorization.
- `frontend/src/lib/modules/plugins/` and `frontend/src/lib/workbench/mobile/` adapt common contracts for the trusted Workbench. `pkgs/` provides reusable UI and runtime packages.
- `sdk/go/` and `sdk/typescript/` expose platform contracts. `plugins/*/` owns manifests, handlers, UI, translations and standalone builds. At the time of this stage, the independent Hello World example also exercised the public SDK; it has since been retired.
- `desktop/` supplies the native destination chooser. `mobile/bundled/` and `frontend/src/composition/android-plugins.ts` compose trusted APK bundles. Adding a Linux plugin requires its manifest and package. Adding a trusted Android bundle also requires entries in the Go and UI composition roots.
- `build/plugins/` retains shared package production. `frontend/tests/plugin-architecture.test.mjs` enforces runtime boundaries, and the host and SDK tests cover registration and authorization.

## Contracts and upgrades

See the SDK guide for manifest declarations, deterministic provider selection, result routing, export and migration. Mail 0.1.2 and Contacts 0.1.1 declare versioned recipient and draft operations. Drive 0.1.1 declares a bounded export source. Existing first-party packages using retired grants need to be replaced after upgrade. At this historical stage the storage move preserved packages, settings and owner data; the first-release baseline has since retired this migration. [Plugin SDK and host](../../PLUGINS.md)

## Verification

- Svelte Check reported zero errors and warnings. All 202 frontend tests passed,
  including the package, architecture, bridge and routing checks. Locale
  validation, Go tests and vet, both SDKs and the standalone plugin checks passed.
  The focused Go tests also passed with the race detector.
- The Linux binary, DEB and tar.gz built and passed package verification.
  All four plugins and Hello World built as independent packages. A standalone
  smoke installed and activated all five through the host, exercised recipient
  lookup and addition over subprocess RPC, exported a versioned file to a test
  writer and confirmed that old owner data was retained.
- The four Android backends cross-compiled. The arm64 AAB and test-signed APK
  built and passed package checks. The native save dialog and the Android
  device UI were outside the local smoke.
- GitHub Actions runs the unchanged Linux and Android workflows on the
  final dev push. [Dev workflow runs](https://github.com/pavlith/milo/actions?query=branch%3Adev)

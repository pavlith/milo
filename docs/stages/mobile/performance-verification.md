# M09 — Performance & Verification

[Roadmap](../../ROADMAP.md) · [Measurement policy](../../PERFORMANCE.md) · [Android Core acceptance](android-core.md)

## Baseline

The reference build is `4ac2062`. [Linux CI](https://github.com/pavlith/milo/actions/runs/47083897133) passed 114 frontend tests (zero failures) and the existing Linux package checks. [Android CI](https://github.com/pavlith/milo/actions/runs/47083897092) passed APK signature, archive, package and version verification. Its Wake log reported the native library as 10.4 MiB (rounded). The [APK artifact](https://github.com/pavlith/milo/actions/runs/47083897092/artifacts/15708825333) is 8,625,142 bytes as a GitHub ZIP including the checksum; this is not the raw APK size. Do not compare it directly with an APK or unpacked library.

## Focused changes

Extension catalog reads and the change subscription now belong to a visibility scope. Pausing the Activity or hiding the WebView cancels in-flight catalog reads, removes the event listener and stops polling. Resume creates a fresh scope and refreshes the current activation list. A stale response from the previous scope cannot remount contributions or publish an error. Explicit owner activation and deactivation retain their shell lifetime, including guarded resource cleanup.

A deterministic regression checks request and listener counts: one subscription while visible, zero while hidden; a hidden refresh issues no request; a new visible scope can apply a fresh response without waiting for a cancelled stale read. The isolated regression passed locally using Node 22.16.0 with type stripping (one test against the exact catalog source). The full repository suite uses the pinned CI toolchain. This is operation-count evidence, not a measured improvement in CPU, launch time or memory.

The existing Android package verification now records exact APK bytes and uncompressed native library bytes in its inspection report. The native library embeds the frontend. `task perf` reports available APK file sizes and counts Android implementation sources; the existing Android build report also captures this JSON after packaging. Keep build-size comparisons on equivalent production builds, with the same ABI and toolchain.

Android CI now also executes the existing frontend suite and focused Go mobile, extension and system graph tests before packaging. Linux keeps its independent checks and Hello World packaging.

## Remaining verification

[Linux CI on `f0da3f2`](https://github.com/pavlith/milo/actions/runs/47095563205) passed. [Android CI](https://github.com/pavlith/milo/actions/runs/47095563221) passed all 115 frontend tests and the focused Go tests, and built the AAB and test APK. The new label assertion failed because the pinned Wails template retains `Wails App` (confirmed in the previous APK badging report). A repository-owned manifest corrects the label while retaining the upstream manifest contracts; corrected Android packaging and size-report CI remain pending. Cold-start latency, frame/input response, idle CPU and PSS on Android have not been measured. A full checkout, pinned local toolchain and Android target were unavailable during this implementation. Do not report those values as zero or claim native UI smoke from a successful package build. Collect comparable measurements and perform the consolidated device checklist before native acceptance.

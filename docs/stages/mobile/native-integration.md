# M08 — Android Native Integration

Milo uses the Android implementation in Wails `v3.2.0-nightly.20261123`. Android recreates its Activity and WebView independently of the Go application. The process guard keeps one module graph. Each Workbench reconnects to Go, restores active extension contributions and loads fresh module snapshots. The Workbench uses Wails Activity pause/resume events and WebView visibility. Presentation work (projections, native command catalogs, search queries and elapsed-time updates) is suspended whenever the Activity is paused or the WebView is hidden. Native resume and document visibility may arrive in either order; both must allow presentation before reconnecting. Before the first native lifecycle event, the shell uses document visibility because startup can miss the initial resume. A resume reloads revisioned snapshots without replaying prior notifications. Page teardown cancels pending reads and removes listeners. Go Settings continues to commit to app-private storage immediately.

| Capability | Android behavior |
| --- | --- |
| Back | The in-app App Bar dismisses overlays, returns from nested screens and uses EditorManager to close resources. Android's system Back belongs to the pinned Activity, which handles WebView history and Activity behavior. Wails provides no interception hook to run the dirty-editor guard. |
| Clipboard | **Output → Copy visible logs** writes using Android ClipboardManager through Wails and reads the value back while Milo has input focus. The UI reports success only after confirmation. |
| Document selection and read | The pinned WebChromeClient opens the system document chooser and accepts content URIs. The trusted Workbench receives an opaque selected file, reads up to 16 MiB per document and drops results from cancelled requests or destroyed shells. No URI or filesystem path is exposed to the caller. |
| Document export | The adapter exposes a typed byte export only when the WebView provides a system save picker. The pinned Wails Go dialog has no Android save implementation. Export remains unavailable on WebViews without the browser capability. |
| Sharing | The adapter uses the Web Share API when available and checks each text or file payload before handing it to the system. The pinned Wails Android share helper sends text through a one-way call that swallows launch errors and has no file-grant contract. The adapter reports sharing unavailable when the WebView lacks Web Share. |
| Connectivity | The Android adapter can query the Wails network snapshot for transport and Internet capability. The value indicates the network's capabilities and can change between calls. |
| Local notifications | Notify still delivers through the in-app inbox and live toasts. The pinned Android notification helper requests permission as part of posting and has no separate permission result before delivery. Milo leaves native delivery unavailable and makes no notification permission requests on startup. |
| Insets, keyboard and theme | On Android 15 and later the Workbench combines WebView safe areas with system-bar insets from the Wails window work area. The shell uses the Activity's resize mode and visual viewport geometry for the keyboard. Status-bar icons follow the active Workbench theme. Explicit Light and Dark modes are stored in Go. |

Document export and sharing accept bytes supplied by trusted Workbench code. They limit file content to 16 MiB and reject path-like filenames. No broad Android storage permission or cross-extension filesystem access is added. File selection remains user-initiated. Cancelling Workbench interest in a file picker discards its result and releases the single-picker reservation when the system chooser closes.

[Wails Activity](https://github.com/wailsapp/wails/blob/v3.2.0-nightly.20261123/v3/internal/commands/build_assets/android/app/src/main/java/com/wails/app/MainActivity.java) · [Wails bridge](https://github.com/wailsapp/wails/blob/v3.2.0-nightly.20261123/v3/internal/commands/build_assets/android/app/src/main/java/com/wails/app/WailsBridge.java)

## Verification

Focused tests cover the process-wide startup guard, projection reconciliation after resuming, native subscription disposal, unavailable capabilities, clipboard read-back, bounded document reads, selection cancellation, and export and share errors. See the [M07 stage](extension-runtime.md#verification) for the extension regressions.

The combined M07–M08 baseline `e390d1b` passed [Linux CI](https://github.com/pavlith/milo/actions/runs/47083133759). [Android CI](https://github.com/pavlith/milo/actions/runs/47083133744) also passed the APK build and artifact checks. [Baseline APK and checksum](https://github.com/pavlith/milo/actions/runs/47083133744/artifacts/15708076517). The subsequent lifecycle correction adds a regression test for native pause while the WebView remains visible, both resume/visibility orderings, and disposal before registration. Verification of that correction (`4ac2062`) passed [Linux CI](https://github.com/pavlith/milo/actions/runs/47083897133) and [Android CI](https://github.com/pavlith/milo/actions/runs/47083897092).

## Device acceptance checklist

The consolidated [Android Core device acceptance](android-core.md#device-acceptance) supersedes this stage checklist. Native Android verification remains pending. File operations without a production UI consumer should be exercised with a trusted development fixture. No Wails upgrade, fork or native patch is required to accept the supported M08 scope.

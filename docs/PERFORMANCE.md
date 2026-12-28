# Performance measurement

Stage 10.3.6.1 starts with a reproducible baseline. Use the same hardware, OS, Wails/GTK/WebKit versions, window size, profile and backend before and after each change. Do not compare development/HMR with a production build.

- Build once with `task build`, then run `task perf` for JSON source counts, direct dependencies and JS/CSS raw/gzip sizes and executable size. Missing artifacts are reported as null. Source counts include tracked Go, TS, Svelte, CSS and MJS implementation files in desktop/core/services/mobile/frontend/src/pkgs/sdk/plugins/examples and the root platform host files, excluding bindings, tests and declarations. The M09 source-count scope differs from earlier reports. A03–A05 source counts include pkgs/; compare only reports with the same scope. The gzip sum compresses each asset separately.
- Start the existing binary with `task run:x11` or `task run:wayland`. Wait for startup and plugin activation to settle, then identify the Milo PID (not the Task runner). Run `task perf PID=<pid> SECONDS=30` without interacting. Repeat three times for a clean profile and an installed/active Hello World profile. Record the median and individual runs. The sample includes surviving descendants, including WebKit helpers; detached or exited processes are excluded. Prefer PSS to summed RSS when available.
- Measure cold launch separately using a consistent launcher and a first usable Workbench marker; record the measurement method and distinguish OS cache state. Use the native inspector or traces for representative input-to-render latencies and RPC counts. Repeat the same task workload and plugin lifecycle sequence; record missing events and maximum reconciliation delay.
- Save baseline JSON and environment notes outside tracked source files. Do not treat old Stage 10.1 metrics as the baseline for the current source, or report unavailable metrics as zero.

For a comparable before/after run, build the instrumentation-only commit `87c94b1` in a detached worktree, then build the current revision in the normal checkout. Run both against equivalent isolated profiles, never concurrently with the same profile. No production telemetry or dependency is required. Native timings and final before/after comparisons remain verification work on the target Linux host.

## Background policy

Tasks subscribe to live events and reconcile snapshots after 1 second while active and 15 seconds while idle. If a start event is lost entirely, discovery can therefore take up to the idle interval plus RPC time; a lost terminal event for a known active task retains the 1 second fallback. Revision gaps request a snapshot immediately, then retry after 250 ms, doubling to a maximum of 5 seconds if the snapshot remains stale or fails. Unchanged revisions are not republished. Dispose cancels all scheduled timers; a transient load failure preserves the last known state.

Plugin invalidation events still refresh immediately. When active or activating plugins exist, reconciliation runs every 5 seconds with the manager open or 10 seconds when closed. Failed reads retry after 5 seconds, and an inactive healthy catalog has no periodic timer. Identical package snapshots do not update the UI store; owner/session cleanup still runs. This deliberately retains the existing List API and does not cache package validation in Go. Test event loss and process failure under native Wails before treating these intervals as final.


## Frontend update policy

The editor workspace is serialized after a 250 ms quiet period and identical serialized snapshots are skipped. The latest manager state is flushed before approving native window shutdown, with pagehide and cleanup fallbacks. An abnormal process termination can lose changes still in the debounce window. LayoutRuntime persists shell geometry separately from editor workspace snapshots.

Output uses a visibility-scoped subscription, reloading the bounded Go snapshot when opened. This trades an additional snapshot on reopening for zero frontend log processing while hidden. Record search text is cached by record identity. Search coalesces immediately settled provider publications without delaying slow providers beyond the existing asynchronous work; stale requests cannot publish queued updates. The current 300-record logger limit does not justify virtualization without further evidence.

Output and Tasks are already loaded via dynamic contribution imports. Keep the notification/toast subscription, Settings theme, and Command Center available at startup. Defer additional dialog code splitting and iframe retention until native measurements justify the added lifecycle complexity.

## Android measurements

The existing `task perf` report includes available Android APK byte counts and Android source files. `task android:verify ARCH=arm64` records exact APK and uncompressed native library sizes in `dist/android/arm64/apk-sizes.txt`; the library includes the embedded frontend. These are build metrics, not runtime memory. Plugin presentation catalog subscriptions, requests and polling suspend while the Activity or WebView is hidden; explicit activation/deactivation retain their shell lifetime. See [M09](stages/mobile/performance-verification.md) for the comparable baseline and pending device measurements.

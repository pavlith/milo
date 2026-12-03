# Performance measurement

Stage 10.3.6.1 starts with a reproducible baseline. Use the same hardware, OS, Wails/GTK/WebKit versions, window size, profile and backend before and after each change. Do not compare development/HMR with a production build.

- Build once with `task build`, then run `task perf` for JSON source counts, direct dependencies and JS/CSS raw/gzip sizes and executable size. Missing artifacts are reported as null. Source counts include tracked Go, TS, Svelte, CSS and MJS implementation files in app/core/modules/frontend/src/sdk/extensions, excluding bindings, tests and declarations. The gzip sum compresses each asset separately.
- Start the existing binary with `task run:x11` or `task run:wayland`. Wait for startup and extension activation to settle, then identify the Milo PID (not the Task runner). Run `task perf PID=<pid> SECONDS=30` without interacting. Repeat three times for a clean profile and an installed/active Hello World profile. Record the median and individual runs. The sample includes surviving descendants, including WebKit helpers; detached or exited processes are excluded. Prefer PSS to summed RSS when available.
- Measure cold launch separately using a consistent launcher and a first usable Workbench marker; record the measurement method and distinguish OS cache state. Use the native inspector or traces for representative input-to-render latencies and RPC counts. Repeat the same task workload and extension lifecycle sequence; record missing events and maximum reconciliation delay.
- Save baseline JSON and environment notes outside tracked source files. Do not treat old Stage 10.1 metrics as the baseline for the current source, or report unavailable metrics as zero.

No production telemetry or dependency is required. Native timings and final before/after comparisons remain verification work on the target Linux host.

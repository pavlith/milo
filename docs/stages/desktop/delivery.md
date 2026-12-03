# Desktop performance and delivery

[Roadmap](../../ROADMAP.md)

## Acceptance criteria

| Stage | Scope | Required acceptance |
| --- | --- | --- |
| 10.3.6 | Performance, final cleanup and verification | Comparable measurements, comprehensive checks, native X11/Wayland regression and release readiness |
| 10.3.6.1 | Baseline and background performance | Adaptive task and extension reconciliation, bounded retry, reproducible measurements |
| 10.3.6.2 | Frontend and rendering optimization | Coalesced workspace persistence, visibility-scoped Output subscription and batched search publications |
| 10.3.6.3 | Legacy and dependency cleanup | Removed obsolete drag-and-drop dependency, unused sidebar component and superseded search helper |
| 10.3.6.4 | Linux desktop integration | Embedded icon, XDG user-local registration, development and release launchers |
| 10.3.6.5 | GitHub Actions & CI/CD | Linux verification, SDK and example checks, downloadable release artifacts, guarded tag publication |
| 10.3.6.5.1 | CI/CD consolidation and artifact standardization | Shared toolchain, consistent platform naming, quick/full policy and versioned artifacts |
| 10.3.6.6 | Final verification and Mail readiness | Full regression checks, native icon and X11/Wayland verification, actual before/after metrics and SDK limitations |
| 11 | Mail extension migration | Separate extension using the Milo mail-client donor; no mail imports in Core; mail data/security migration plan |
| 12 | Marketplace and public distribution | Actual isolation/trust policy, package integrity, publisher validation, update rollback and registry UI |

## Stage 10.3.6.1 implementation — native verification pending

[Performance measurement and background policy](../../PERFORMANCE.md). Baseline instrumentation commit: `87c94b1` (before the polling changes). Tasks reconcile every 1 second while active and 15 seconds while idle. Revision gaps trigger immediate reconciliation, with bounded exponential retry on stalled or failed reads. Unchanged revisions are not published. Extension catalog polling stops when inactive and healthy, uses 5 seconds with the manager open and 10 seconds when closed with live sessions, and suppresses identical catalog publications while preserving lifecycle reconciliation.

| Check | Result |
| --- | --- |
| Projection unit tests | All six tests in `frontend/tests/projection.test.mjs` passed under Node 22.16.0 with `--experimental-strip-types`, using source and test files with Git blob hashes identical to the committed files. |
| Projection standalone TypeScript check | Passed with the locally available TypeScript compiler and strict DOM/ES2022 options. |
| Measurement script smoke | Passed under Node 22.16.0 against a temporary Git repository and a Linux sleep process; missing build artifacts were null and CPU/RSS/PSS sampling produced a report. This is not a Milo performance measurement. |
| Full frontend/Go checks and native smoke | Pending. Repository Go 1.26, pnpm, Task and Wails toolchain are unavailable in the connector environment. |

Expected steady-state Task snapshot frequency falls from 60 to 4 requests/minute while idle; active fallback stays at one request/second. Active extension catalog fallback with a closed manager falls from 12 to 6 requests/minute. These are nominal timer rates, not measured RPC throughput. Lost task-start events may take up to 15 seconds plus RPC time to discover; missed extension lifecycle events while the manager is closed may take up to 10 seconds plus RPC time. Native event delivery, startup, CPU, memory, full builds and final comparable measurements must be verified on the target Linux host.


## Stage 10.3.6.2 implementation — native verification pending

Workspace persistence now uses a 250 ms debounce and compares serialized version-3 snapshots with the last successful write. The approved native shutdown path flushes the current manager state before resolving the close request; pagehide and root cleanup flush pending state. No storage format change.

Output subscribes to the Go-backed projection only while visible, requesting a fresh bounded snapshot on reopen. Its cached lowercase search text is keyed by immutable record identity, and normal oldest-record eviction uses a slice. Search indexes open resource choices per request, caches deduplication keys within each request and coalesces provider completions in a microtask. Cancellation and owner validation remain unchanged. Output and Tasks already use lazy contribution loading; Settings, Extensions, Command Center and notification UI remain unchanged pending native startup and first-open profiling. No iframe cache, new dependencies or speculative virtualization.

| Check | Result |
| --- | --- |
| Isolated persistence and log helper checks | 3/3 passed with Node 22.16.0 and experimental TypeScript stripping. Source hashes for state.ts, editors/model.ts, editors/persistence.ts and logger/records.ts matched the committed files. Storage and editor registry were mocked; the manager constructor was not exercised. |
| Repository regression suites | Added two persistence tests, a log record test and a search batching/cancellation test; full suite not run in this environment. |
| Svelte type checks, production build and native smoke | Pending; pinned toolchain and dependency installation are unavailable here. |

Native checks must include reopening Output after hidden logging, scrolling/copying/selection with front eviction, rapid workspace changes followed by approved or cancelled close, and progressive search with slow and cancelled providers. The reduced write/request and rendering workload follows from the implementation; actual latency, startup, CPU and memory improvements have not been measured.


## Stage 10.3.6.3 implementation — verification pending

A targeted source review of the Workbench UI, editor drag-and-drop path, system views and search implementation removed the unused `svelte-dnd-action` package and its three lockfile entries, the unreferenced Sidebar GroupLabel wrapper and barrel export, and the old substring-based search helper superseded by Stage 10.3.5 fuzzy matching. Native drag-and-drop, existing shadcn-svelte components, SDK contracts and Hello World packaging remain unchanged.

Direct frontend dependency count: 24 → 23. The cleanup commit `bfb64f8` removes 56 lines across five files (including manifest and lockfile), with one source file deleted. A static comparison confirmed that all 23 direct dependency specifiers match the lockfile importer, with no remaining entries for the removed package. Frozen-lockfile installation and full type checking, tests and build were not run: the native toolchain is unavailable in this environment. The full repository-wide dead-code and generated-CSS audit was limited by connector request limits; potentially dynamic translation keys, animation utilities, transitive dependencies and public APIs were deliberately retained rather than removed without sufficient evidence. Further confirmed unused code may be removed during final verification.


## Stage 10.3.6.4 implementation — native verification pending

The existing M mark is retained as a white glyph on a charcoal rounded square. SVG and 256×256 PNG assets share the same design; the PNG is embedded through the pinned Wails application and Linux window icon options. The GTK ProgramName, ApplicationID, desktop filename, StartupWMClass and icon name use the existing identifier `io.github.pavlith.milo.platform`. The Wails nightly source at the pinned tag was checked for the supported fields; no Wails upgrade or new configuration schema fields were needed.

`task icon:install` registers resources in user-local XDG directories. All Linux development and run tasks invoke it automatically. Managed development launchers use the checkout's absolute `bin/milo` path and do not start HMR; they never replace a non-development launcher. An old launcher without an icon is preserved with a warning and can be upgraded through the release installer or manually. Release packaging includes both icon assets and the shared `install.sh` script, which installs the binary in `$HOME/.local/bin` and registers a launcher with an absolute executable path. No sudo, new dependencies or user profile deletion.

| Check | Result |
| --- | --- |
| Shell syntax and isolated desktop integration tests | Passed: custom/default XDG data home, paths with spaces and percent signs, repeat registration, byte-identical assets, explicit release install and preservation of the installed launcher. Git blob hashes for both scripts, icon assets and desktop template matched the tested files. The test release uses a stub executable. |
| Embedded PNG decode | Passed with Go 1.23.2 using the icon test and a standalone embed declaration; decoded 256×256 PNG. The full Wails application was not compiled. |
| Desktop file validator | Not installed in the current environment; the test uses it automatically when available. |
| Native GNOME X11/Wayland and release archive | Pending: full build, actual archive packaging, dock/Activities/Alt+Tab grouping, native titlebar icon and cache refresh must be checked on the target Linux host. |

The development launcher refers to the current checkout; moving or removing that checkout requires re-registration or removal of the managed entry. Additional desktop environments and actual icon rendering remain native verification work in 10.3.6.6.


## Stage 10.3.6.5 implementation — first CI run pending

[Linux CI workflow](../../../.github/workflows/ci-linux.yml) verifies pushes and pull requests targeting dev/main on a GitHub-hosted Ubuntu 24.04 amd64 runner. The toolchain uses Go 1.27.3, the repository Node version and pnpm package-manager pin, Task v3.54.0 and the Wails CLI version from go.mod. Go modules and both pnpm lockfiles are cached. Linux development packages include GTK4, WebKitGTK 6.0 and desktop-file-utils.

The workflow runs the existing Taskfile verification, checks generated bindings for drift, runs host and SDK race tests, packages the independent Hello World extension and packages the verified production binary without a second production build. It checks archive checksums, the executable version and user-local installation in a temporary profile. Successful runs upload the Core archive, SHA-256, build-size metrics and a separate Hello World archive (retaining executable permissions).

[Release workflow](../../../.github/workflows/release-linux.yml) reuses the same verification on manual dispatch or version-tag push. Manual dispatch only creates artifacts. Publication requires a matching vMAJOR.MINOR.PATCH tag on a commit reachable from main and a successful build. Only the publish job receives contents-write permission. No tag, release, branch merge, required status check or repository setting was created or changed by this stage.

The workflow files and Taskfile changes were committed to dev. At initial inspection GitHub returned no run for the workflow-introduction commit. Subsequent [Linux CI #47057512794](https://github.com/pavlith/milo/actions/runs/47057512794) passed on 2026-12-03. Tagged release publication remains unverified. GUI startup, icon matching and interactive X11/Wayland smoke tests are not covered by this headless workflow and remain Stage 10.3.6.6 requirements.


### Debian package delivery

Linux release packaging now produces `milo_VERSION_amd64.deb` alongside the portable tar.gz, using the same validated binary and license staging directory. Debian packaging uses dpkg-deb and dpkg-shlibdeps (dpkg-dev required), explicit GTK4/WebKitGTK 6.0 and hicolor runtime dependencies, a system desktop entry and both icon sizes. CI verifies checksums, package metadata and installation/removal through APT on Ubuntu 24.04. Tagged releases include both formats and their checksums. No package is published or installed on the user's system by this change. CI execution and cross-distribution compatibility remain to be verified.


## Stage 10.3.6.5.1 implementation — refactored CI verification pending

See [CI/CD](../../CI.md). Renamed three workflows, extracted shared toolchain installation, introduced .go-version, moved package validation to scripts and Taskfile, and split quick dev checks from full main/manual/release checks. Linux retains DEB and portable tar.gz delivery, Android retains test-signed arm64 APK delivery, and the example archive now uses its own manifest version. Reports are separate from installable package artifacts. Existing public development commands, pinned tools, Linux and Android application IDs, and test-signing behavior remain unchanged. Documentation-only pushes are filtered, while all PRs retain checks.

The original successful runs remain historical verification, not proof of the new workflow. Refactored Linux/Android CI and full mode must be verified; no release was published, no branch protection changed, and no timing improvement is claimed yet.

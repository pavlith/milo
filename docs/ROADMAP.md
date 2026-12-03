# Implementation roadmap

The table records shipped stages and the acceptance criteria for planned work. See [CODEX.md](CODEX.md).

| Stage | Scope | Status | Required acceptance |
| --- | --- | --- | --- |
| 00 | Slicer workbench extraction | Completed | Domain-neutral web shell builds; no active Java/reverse-engineering/script loader code; reusable panes/tabs retained |
| 01 | Go + Wails 3 host | Completed | Linux native dev/build; embedded frontend; clean start/stop; paths and minimal typed host bridge |
| 01.1 | Milo rebrand and architecture consolidation | Completed | Milo Linux build and native smoke; aligned architecture, documentation and Stage 05 Task contract |
| 02 | Seven-region Workbench and unified Header | Completed | Seven regions, native Linux window controls with system fallback, independent persisted panes, owner-scoped menu contributions and neutral shadcn theme |
| 03 | Tabs/editor groups | Completed | Preview, pin, close, reopen, reorder, dirty protection, bounded split, restore and lazy registry resolution |
| 04 | Module lifecycle and registry | Completed | Explicit dependencies/start/stop/cleanup, duplicate/cycle handling, no domain coupling |
| 05 | Settings, Notify, Logger & Task | Completed | Settings persistence, notifications, Output, cancellable Go tasks, bounded history and Task UI with zero extensions required |
| 06 | Action, Search and Command Palette | Completed | Unified dispatch, contextual shortcuts, cancellable provider search, notification actions and native Linux smoke |
| 07 | Contribution registry | Completed | Live owner-scoped catalogs for all nine contribution kinds; protected editor cleanup and activation rollback; test module registers through the shared contract |
| 08 | SDK and extension host | Completed | Versioned Go and TypeScript SDKs, explicit local package lifecycle, supervised JSON-RPC, owner-scoped permissions and native UI isolation |
| 09 | Independent Hello World extension | Completed | Separate frontend and backend artifacts, local install and reactivation, sidebar/editor/footer, actions and search, logging and notifications, failure isolation |
| 10 | Core 0.0.1 | Completed | Linux amd64 archive and SHA-256; native X11 and Wayland smoke; empty and installed profiles; release docs, attribution and known limitations |
| 10.1 | Legacy cleanup and optimization | Completed | One current workspace format, canonical Go module and bindings, smaller Core and native Hello World regression smoke |
| 10.2 | Workbench UX and editor optimization | Implemented; verification pending | Editor group lifecycle, toolbar, merge/maximize, MRU, tab navigation and native regression checks |
| 10.3.1 | Design system and UI responsiveness | Completed | Shared light/dark tokens, compact Workbench dimensions, immediate controls, 200 ms tooltips and focused X11 visual check |
| 10.3.2 | Header, Activity Bar and layout management | Completed | Responsive Header overflow, durable activity selection, shared layout actions and temporary Focus Mode |
| 10.3.3 | Bottom Panel, Output, Tasks and Status Bar | Completed | Transient panel maximization, durable tab selection, scroll-aware Output, task filters and cancellation, and compact Status Bar controls |
| 10.3.4 | Settings, Extensions and Notification Center | Completed | Remembered Settings categories, guarded local extension management, and inbox filters with Do Not Disturb |
| 10.3.5 | Command Center and keyboard navigation | Implemented; verification pending | Fuzzy search, ranked commands, bounded recents, shortcut reference and visible-region navigation |
| 10.3.6 | Performance, final cleanup and verification | In progress | Comparable measurements, comprehensive checks, native X11/Wayland regression and release readiness |
| 10.3.6.1 | Baseline and background performance | Implemented; native verification pending | Adaptive task and extension reconciliation, bounded retry, reproducible measurements |
| 10.3.6.2 | Frontend and rendering optimization | Implemented; native verification pending | Coalesced workspace persistence, visibility-scoped Output subscription and batched search publications |
| 10.3.6.3 | Legacy and dependency cleanup | Implemented; verification pending | Removed obsolete drag-and-drop dependency, unused sidebar component and superseded search helper |
| 10.3.6.4 | Linux desktop integration | Implemented; native verification pending | Embedded icon, XDG user-local registration, development and release launchers |
| 10.3.6.5 | GitHub Actions & CI/CD | Implemented; Linux CI passed | Linux verification, SDK and example checks, downloadable release artifacts, guarded tag publication |
| 10.3.6.5.1 | CI/CD consolidation and artifact standardization | Implemented; refactored CI verification pending | Shared toolchain, consistent platform naming, quick/full policy and versioned artifacts |
| 10.3.6.6 | Final verification and Mail readiness | Planned | Full regression checks, native icon and X11/Wayland verification, actual before/after metrics and SDK limitations |
| 11 | Mail extension migration | Planned | Separate extension using the Milo mail-client donor; no mail imports in Core; mail data/security migration plan |
| 12 | Marketplace and public distribution | Planned | Actual isolation/trust policy, package integrity, publisher validation, update rollback and registry UI |

Stages 00–10.1, including 01.1, make up Core MVP. Its mandatory modules are `settings`, `notify`, `logger`, `task`, `search`, `action` and `extensions`. Mail, Contacts and Calendar are independent follow-up extensions. Public third-party distribution depends on the isolation and trust requirements in Stage 12.

## Mobile Foundation (parallel roadmap)

| Stage | Scope | Status |
| --- | --- | --- |
| M01 | Android Bootstrap & APK Proof of Concept | Completed (ARM64 CI and owner-reported phone smoke) |
| M02 | Shared Workbench Runtime | In progress |
| M02.1 | Shared registry graph and shell-owned initialization | Implemented; Linux/Android CI passed, phone regression pending |
| M02.2 | Shared contribution and runtime lifecycle | Implemented; Linux/Android CI passed, native regression pending |
| M02.3 | Shared search and navigation contracts | Implemented; CI and native regression pending |
| M02.4 | Runtime parity and verification | Planned |
| M03 | Platform Abstraction Layer | Planned |
| M04 | Mobile Design System | Planned |
| M05 | Mobile Workbench & Navigation | Planned |
| M06 | System Module Mobile UI | Planned |
| M07 | Mobile Extension Runtime | Planned |
| M08 | Android Native Integration | Planned |
| M09 | Performance & Verification | Planned |
| M10 | Android Core 0.0.1 | Planned |

M01 requires a successful APK build, a device or emulator smoke, a genuine
Go binding and correlated event, private storage verification and an unchanged
Linux build. See [MOBILE.md](MOBILE.md) for commands and remaining checks.

## Stage 00 verification

Commit `013444b` extracted the domain-neutral shell from Slicer and is the first commit in Milo. It retained reusable pane resizing, one editor group with three lazy local views, tab metadata and theme persistence, shadcn-svelte primitives and reusable CodeMirror components. The extraction removed Java analysis, decompilers, JDK and workspace search, remote imports and sharing, and the script runtime and its SDK.

The baseline in the original Slicer repository used Node.js 26.13.0 and pnpm 10.19.0. The final test, type-check, and build used the pinned Node.js 22.19.0 with pnpm 10.19.0. [Slicer baseline `8e08277`](https://github.com/pavlith/slicer/commit/8e082774fddb293859c0f3ae7ccb6c07bb6bf5a5)

| Check | Baseline | Stage 00 result |
| --- | --- | --- |
| `pnpm install --frozen-lockfile` | Passed. pnpm reported skipped build scripts for `sharp`. | Passed in a clean temporary directory with the final manifests and lockfile. |
| `pnpm test` | No test script. | Eight tests passed for tab operations, pinned protection, ordering, and validated state restore. |
| `pnpm check` | Passed with two CSS warnings for `app-region`. | Passed with zero errors and zero warnings. |
| `pnpm build` | Passed with warnings for browser-externalized decompiler imports, direct `eval`, ineffective dynamic imports, and plugin timings. | Passed without warnings. |
| `pnpm preview --host 127.0.0.1 --port 4173 --strictPort` and Chrome 157 headless smoke | — | Verified all seven regions, opening and focusing tabs, keyboard palette search, pinning, pointer and keyboard reorder, bulk and explicit close, horizontal and vertical resize, collapse, reload, corrupt-state recovery, and light/dark/system modes. No client warnings or exceptions. |
| Production artifact and request audit | — | Source, lockfile and `dist/` contained no removed domain or loader markers. The production build emitted no WASM assets. The browser ignored the old script and remote-file query parameters and made no corresponding requests. |

The Stage 00 editor used one tab instance per local view. The secondary sidebar and bottom panel contain neutral empty states. New strings use English fallback in locales where a translation is unavailable. Browsers may reserve Ctrl+W for the browser tab.

## Stage 01 detail — native Linux host

Commit `5703287` added the native window under the historical Slicer name. The existing frontend and its updated pnpm dependencies moved to `frontend/`. Wails 3.1.0 uses GTK4 and WebKitGTK 6.0, the Wake build configuration, and an embedded production frontend. The backend resolves config and cache paths using Go's XDG-aware path functions. The workbench uses a generated TypeScript binding and a window-scoped typed event when it mounts.

Verification used Ubuntu 26.10 on Linux amd64, Go 1.27.3, GTK 4.24.1, WebKitGTK 2.52.6, Node.js 26.13.0 and pnpm 10.19.0.

| Check | Result |
| --- | --- |
| `wails3 generate bindings -ts -i -d frontend/bindings` | Generated the host service binding and typed event definitions. |
| `pnpm -C frontend check`, `pnpm -C frontend test`, `pnpm -C frontend build` | Zero type errors or warnings, eight passing workbench tests and a successful Vite production build. |
| `go test ./...`, `go vet ./...` | Passed. The Core test covers Linux default paths and XDG overrides. |
| `WAILS_EXP_USE_WAKE=1 wails3 build` | Built `bin/slicer`, an amd64 ELF linked against GTK4 and WebKitGTK 6.0. |
| `WAILS_EXP_USE_WAKE=1 wails3 dev` and WebKit smoke | Vite served on loopback and the native window rendered the workbench. Verified the generated Go call and typed event payload, opening and closing tabs, toggling all three panes, applying light and dark styles, and selecting system mode. Ctrl+C ran the shutdown hook and exited with code 0. |
| Production binary from a separate working directory | Embedded workbench opened with no dev server. Native accessibility actions verified tab activation and closing, visibility of all three panes, and persistence of light, dark and system preferences. Closing the window ran the service shutdown hook and exited with code 0. |

GTK 4.24 emits deprecation warnings for Wails' X11 calls when compiling the dependency, and JavaScriptCore reports that it overrides an existing signal handler at startup. Closing the dev window before stopping Wake runs the service shutdown hook, but the Wake supervisor reports a backend exit and returns code 1. Stop dev with Ctrl+C in the terminal. Linux was the verified platform. Workbench preferences used WebKit local storage.

## Stage 01.1 verification

**Completed.** Commit `2168136` rebrands the platform as Milo. The GTK ID and XDG paths keep the platform's profile separate from the mail-client donor. Milo starts with a fresh WebKit profile. Stage 01 stored only local Workbench preferences, so this stage did not add a profile migration. The public Go namespace remains open. [Repository identity](../README.md#repository-and-license)

Verified on Ubuntu 26.10 amd64 with Go 1.27.3, GTK 4.24.1, WebKitGTK 2.52.6, Wails 3.1.0, Node.js 26.13.0 and pnpm 10.19.0.

| Check | Result |
| --- | --- |
| `pnpm -C frontend install --frozen-lockfile --offline` | Passed. The lockfile's root importer contains dependencies and has no package name field. The dependency pins and lockfile stayed intact. |
| `wails3 generate bindings -ts -i -d frontend/bindings` | Passed. Generated the service under `milo.local/platform` and the typed `milo:host-ready` event. The native build regenerated the same files. |
| `pnpm -C frontend check`, `pnpm -C frontend test`, `pnpm -C frontend build` | Zero type errors or warnings, eight passing Workbench tests and a successful production build. |
| `go test ./...`, `go vet ./...` | Passed. The Linux path test covers defaults and overrides for config, data and cache. |
| `WAILS_EXP_USE_WAKE=1 wails3 build` | Produced `bin/milo` and the Wake artifact `milo`. The amd64 ELF links to GTK4 and WebKitGTK 6.0. |
| `desktop-file-validate build/linux/io.github.pavlith.milo.platform.desktop` | Passed. |
| Native production smoke with an isolated XDG profile and separate working directory | The embedded Workbench rendered in the Milo window and the readiness binding reached Go. Verified the GTK-scoped WebKit data and cache paths, opening and closing tabs, toggling three panes, and persistence of light, dark and system preferences. Closing the window ran the shutdown hook and exited with code 0. |
| Repository-wide case-insensitive identifier search | Remaining Slicer references are source attribution, the original Slicer repository URL and historical roadmap evidence. Application code, build configuration and generated bindings use Milo identifiers. |

Distribution packaging is outside this verification. JavaScriptCore still reports the pre-existing signal handler override during startup. The native smoke passed and exited cleanly.

## Stage 02 verification

The Workbench has a 36 px unified Header, the existing palette behind the Command Center, independent PaneForge sidebars and panel, and a shadcn-svelte Menubar backed by the local Menu Registry. The version 1 workspace format remains readable. Action was integrated in Stage 06 and the shared Contribution Registry in Stage 07. [Workbench contract](WORKBENCH.md)

Verified on Ubuntu 26.10 amd64 with Go 1.27.3, GTK 4.24.1, WebKitGTK 2.52.6, Wails 3.1.0, Node.js 26.13.0 and pnpm 10.19.0.

| Check | Result |
| --- | --- |
| `pnpm -C frontend check`, `pnpm -C frontend build` | Passed with zero frontend errors or warnings. |
| `pnpm -C frontend test` | 12 tests passed. Coverage includes ownership, ordering, nested menu registration, removal and guarded dispatch, workspace size restoration and existing tab operations. |
| `go test ./...`, `go vet ./...` | Passed. |
| `WAILS_EXP_USE_WAKE=1 wails3 build` | Built `bin/milo` with embedded frontend assets on Linux amd64. |
| Chrome headless smoke on the production frontend | Verified the seven regions, 36 px Header, keyboard navigation and View checkmarks, independent pane controls, pointer resizing of all three panes, reopen and reload, invalid workspace recovery, Light, Dark and System themes, and tab open, pin, reorder and close. No client warnings or exceptions. |
| Native production smoke on GNOME Wayland | Started from a separate working directory with isolated XDG storage. Verified maximize and restore controls, all pane toggles, theme persistence, tab open and close, and clean shutdown through the custom Close button. |
| Native production smoke on X11 with Xvfb and Openbox | Verified drag from empty Header space, Command Center exclusion from drag, edge resize, double-click maximize and restore, reactive icons after window manager actions, and minimize. Verified system decorations and close with `MILO_NATIVE_TITLEBAR=1`. After restart with the prior XDG profile, verified the active tab and theme, then quit cleanly using File → Quit Milo from the keyboard. |

Pointer drag and resize were verified on X11. Wayland pointer behavior and other platforms were outside the smoke coverage. Wails 3.1 leaves the GTK frame title empty in frameless mode. Launch with `MILO_NATIVE_TITLEBAR=1` on Linux for system decorations. GTK's Wails X11 deprecation warnings and the JavaScriptCore signal handler message also appeared in the Stage 01 environment.

## Stage 03 verification

Stage 03 adds the typed Editor Registry, independent editor instances and up to two resizable groups. One dirty-close lifecycle covers tabs, groups, owner cleanup and native close or quit. Workbench storage version 2 migrates version 1, restores supported resources and keeps sample content in memory. [Workbench editor contracts](WORKBENCH.md#tab-and-editor-model)

Verified on Ubuntu 26.10 amd64 with Go 1.27.3, Wails 3.1.0, GTK 4.24.1, WebKitGTK 2.52.6, Node.js 26.13.0, pnpm 10.19.0 and Chrome 157.

| Check | Result |
| --- | --- |
| `pnpm -C frontend test` | 23 tests passed. Coverage includes tab identity, singleton and resource behavior, previews, dirty close, save failure and cancellation, pinned tabs, groups, moves, history, registry ownership, unavailable renderers and persistence. |
| `pnpm -C frontend check`, `pnpm -C frontend build` | Passed with zero frontend errors or warnings. Welcome, Appearance and Sample were emitted as lazy renderer chunks. |
| `go test ./...`, `go vet ./...` | Passed. Host tests cover startup close, pending request cancellation and rejection of stale decisions. |
| `WAILS_EXP_USE_WAKE=1 wails3 build` | Generated the typed close event and binding and built the Linux amd64 binary with the embedded frontend. |
| Chrome headless on the production frontend | Verified the seven regions, lazy renderer loading, preview replacement and promotion, resource duplicates, shortcuts and palette, dirty tab moves by drag and keyboard, direct Save and Discard, pointer and keyboard split resizing, group close confirmation, reload, v1 migration, corrupt storage recovery and all three theme modes. No client warnings or exceptions. |
| Native production smoke on X11 with Xvfb and Openbox | Launched from a separate working directory with an isolated XDG profile. Cancel preserved the sample draft when closing via the custom window control, File → Quit and the window manager's Alt+F4 with system decorations. Save and Discard each allowed a clean host shutdown. Restart restored the sample tab. |

Sample text and recent close history live in the current session. Layout and supported tab references survive restart. The split is horizontal and bounded to two groups. Browser-reserved shortcuts depend on the browser. Linux X11 was the native verification target for this stage. The isolated X11 smoke reported Mesa's DRI3 warning and the pre-existing JavaScriptCore signal handler message.

## Stage 04 verification

The desktop Host starts and shuts down a per-host module manager through the Wails service hooks. The manager validates the complete graph, reports lifecycle snapshots, rolls back partial startup and releases each owner's resources. All registered built-ins are essential. Stage 05 will supply the first production registrations. [Module contract](MODULES.md#common-lifecycle)

Verified on Ubuntu 26.10 linux/amd64 with Go 1.27.3 and Wails 3.1.0.

| Check | Result |
| --- | --- |
| `gofmt`, `go test ./...`, `go vet ./...` | Formatted the changed Go files. All packages passed. Module tests exercise invalid definitions, duplicate IDs, missing and cyclic dependencies, deterministic order, snapshot isolation, rollback after partial initialization, stop and cleanup errors, owner isolation, cancellation and repeated shutdown. |
| `go test -race ./core/module ./app` | Passed, including overlapping startup and shutdown, concurrent shutdown callers, timed waiting and snapshots during callbacks. |
| `pnpm -C frontend test`, `check`, `build` | All 23 tests passed. Svelte reported zero errors and warnings. Vite built the Workbench and lazy editor chunks. |
| `WAILS_EXP_USE_WAKE=1 wails3 build` | Built the embedded Linux binary at `bin/milo`. Regenerated bindings matched the checked-in files. |
| Native X11 smoke with Xvfb, Openbox and isolated XDG storage | The Workbench reported readiness on both launches. Cancel kept a sample draft intact through custom Close, File → Quit and Alt+F4 with system decorations. Save and Discard each ran host shutdown and exited with code 0. The sample tab was restored on restart. |

Shutdown is cooperative. Module callbacks must observe the shared deadline. Lifecycle failure scenarios use test modules, while the native smoke exercises the production host with an empty module inventory. The environment produced the existing GTK X11 deprecation warnings, Mesa DRI3 warning and JavaScriptCore signal-handler message.

## Stage 05 verification

Stage 05 ships Settings, Logger, Notify and Task through the existing module lifecycle. Settings writes versioned XDG preferences. The Workbench adds its singleton editor, Output and Tasks tabs, the Notification Center and footer indicators. All four work with an empty extension profile. [Module APIs and limits](MODULES.md#implemented-services) · [Workbench integration](WORKBENCH.md#system-modules)

Verified on Ubuntu 26.10 linux/amd64 with Go 1.27.3, Wails 3.1.0, GTK 4.24.1, WebKitGTK 2.52.6, Node.js 26.13.0 and pnpm 10.19.0.

| Check | Result |
| --- | --- |
| `gofmt`, `go test ./...`, `go vet ./...` | Passed. Coverage includes settings persistence, recovery and owner isolation, log retention and redaction, notification read and dismissal, and determinate, indeterminate, successful, failed and cancelled tasks. The host test covers the production registrations and lifecycle. |
| `go test -race ./core/module ./modules/... ./app` | Passed, including concurrent task progress and cancellation and owner-scoped cleanup. |
| `wails3 generate bindings -ts -i -d frontend/bindings` | Generated the Host and four Workbench facades with typed event definitions. The native build used the same generated bindings. |
| `pnpm -C frontend test`, `check`, `build` | 31 tests passed, Svelte reported zero errors and warnings, and Vite built the production bundle with the lazy Settings editor. |
| `WAILS_EXP_USE_WAKE=1 wails3 build` | Built the Linux binary with embedded Workbench assets at `bin/milo`. The install used the existing pnpm 10 store and frozen lockfile. |
| Native Linux smoke on GNOME Wayland with isolated XDG storage | The production binary loaded the embedded Workbench from a separate working directory. A temporary Go fixture using the same Workbench build verified determinate and indeterminate progress, cancellation through the generated binding, success, a user-safe failure, a live toast, inbox read/dismiss/clear, structured log redaction, Output filtering and clearing, Settings search and resets, and all three theme choices. |
| Native Workbench regression smoke | Verified the new menu entries alongside editor split, bottom Panel resize, maximize and restore, and dirty-window close. Cancel preserved the draft and Discard exited cleanly. The production binary later restored the resized Panel, both groups, sample tabs and the Dark setting from that profile. |

The task fixture is test-only. Logs, notifications and recent tasks retain a bounded history for the running host. Notifications use in-app delivery. A background operation must cooperate with context cancellation for cleanup to finish within the shutdown budget. Native verification covered Linux Wayland. The smoke environment reported the existing Wails GTK X11 build deprecations and JavaScriptCore signal-handler message.


## Stage 06 verification

Action and Search are built-in modules with owner-scoped registrations and disposal. The Workbench dispatches local actions in Svelte and calls Go actions through generated Wails bindings. One Command Center hosts both modes. The Go Tasks provider searches live task history. Action references from search and notifications use the same dispatcher as menus and shortcuts. [Module APIs](MODULES.md#action) · [Workbench interaction](WORKBENCH.md#command-palette-and-search)

Verified on Ubuntu 26.10 linux/amd64 with Wails v3.2.0-nightly.20261123, Go 1.27.3, GTK 4.24.1, WebKitGTK 2.52.6, Node.js 26.13.0 and pnpm 10.19.0.

| Check | Result |
| --- | --- |
| `task bindings` | Generated the typed Action and Search facades, notification action arguments and window-scoped catalog events. |
| `task check` | Svelte reported zero errors and warnings. Go vet passed. |
| `task test`, `task test:race` | All 37 frontend tests and all Go packages passed. Race coverage includes the new module registries. Tests exercise duplicate IDs, argument and ownership checks, shortcut conflicts, dirty close, progressive results, timeouts, provider isolation and stale responses. |
| `task build` | Wake built the Linux amd64 production binary with the embedded Workbench. |
| `task run:x11` with Xvfb and isolated XDG storage | Verified command execution, editor and settings search, tab shortcuts, modal isolation, focus restoration, pane toggles, the Go Clear Output action, dirty-close protection and clean shutdown. |
| Native X11 smoke with a temporary Go fixture | Invoked the Tasks action from a live toast and Notification Center. Verified Go-backed task search, cancellation reaching a Go provider and partial results remaining available when another provider failed. |

The native smoke covered X11. Some chained synthetic keystrokes in Xvfb reached a native GTK text widget. The focused scenarios were verified separately. Search covers commands, registered editors, preferences and in-memory task history. The temporary smoke test fixture stayed outside the shipped application.


## Stage 07 verification

The shared Contribution Registry registers activities, views, editor types, menus, Header actions, panels, status items, actions and search providers for trusted Workbench code. Built-in contributions and native catalog projections use the same registration contract. Owner cleanup protects dirty tabs, and failed batches roll back their registrations. The test fixture stays outside the shipped application. [Workbench contract](WORKBENCH.md#contribution-registry)

| Check | Result |
| --- | --- |
| `task check` | Svelte reported zero errors and warnings. Go vet passed. |
| `task test` | All 40 frontend tests and all Go packages passed. The fixture covers all nine kinds, namespacing, duplicate IDs, owner isolation, disposal, rollback and dirty close cancellation. |
| `task build` | Wails built `bin/milo` for Linux amd64 with the embedded Workbench. |

Full native and cross-platform release verification belongs to Stage 10.


## Stage 08 verification

The Extensions module installs local directories and supervises optional Go backends over JSON-RPC 2.0. The Workbench projects validated metadata into its Contribution Registry, authorizes API calls against the activation, and renders isolated extension UI. API v1 targets trusted developer packages. [SDK and host contract](EXTENSIONS.md)

| Check | Result |
| --- | --- |
| `task bindings`, `task check` | Generated the Extensions Workbench bindings. Svelte reported zero errors and warnings, and Go vet passed. |
| `task test` | All 40 frontend tests and all Go packages passed. The Extensions tests cover manifest and path validation, permission and owner checks, malformed RPC and cancellation, activation rollback, process failure and retained data. |
| `task build` | Wails built `bin/milo` for Linux amd64. |
| Focused native X11 spike | On Ubuntu 26.10 with GTK 4.24.1 and WebKitGTK 2.52.6, a temporary local package rendered isolated Sidebar and Editor frames. Both connected over the TypeScript SDK. Reading the parent DOM and fetching the Wails runtime endpoint failed. The privileged Wails globals were unavailable, the pinned native child-frame guard was present, and the bridge rejected an ungranted notification and a foreign action reference. Both frames and the Activity Bar contribution disappeared on deactivation. |

A local package must be trusted by the user. Native subprocesses use the user's OS privileges. The UI spike covered X11 and the pinned WebKitGTK build. Full release and cross-platform verification remain Stage 10 work.


## Stage 09 verification

Hello World builds from `extensions/examples/hello-world` with its own Go module and frontend lockfile. It uses the public Go and TypeScript SDKs. The same HTML package renders a Primary Sidebar view, an interactive editor, and a footer status item. [Build and install instructions](../extensions/examples/hello-world/README.md)

| Check | Result |
| --- | --- |
| `task build` in Milo and `task package` in Hello World | Built the Linux amd64 host, standalone Go backend and bundled Svelte 5 frontend. The example's Svelte check reported zero errors and warnings. |
| Focused native X11 smoke | Installed and activated the local package. Rendered its activity, sidebar, editor and footer. Opened the editor through Help, the command palette and a Go-backed Search result. Sent a greeting from the editor, confirmed the owner-labelled Go log and received the notification. |
| Lifecycle and failure in the same X11 session | Rebuilt and reinstalled the example while Milo stayed open. Deactivated and reactivated it and reopened its editor. Killed only the extension subprocess and verified that Milo stayed available, removed the extension surfaces and reported failure. Uninstall removed package files and preserved its data directory. |

The example package targets Linux amd64. Editor input is transient. Full release verification belongs to Stage 10.


## Stage 10 verification

The Core 0.0.1 Linux amd64 archive contains the production binary, desktop launcher, installation instructions, changelog and third-party notices. `task release` checks the binary, frontend and Wails product version and writes the archive and SHA-256 file under `dist/release/`. [Install instructions](../build/linux/INSTALL.md) · [Changelog](../CHANGELOG.md)

| Check | Result |
| --- | --- |
| `task verify` and final frontend checks | Locked dependencies, bindings, Go vet, all Go packages and production build passed. After the Tasks projection correction, Svelte reported zero errors and warnings and all 41 frontend tests passed. |
| `task test:race`, `task sdk:check`, `task sdk:test`, `task sdk:test:race` | Host and module race checks passed. Independent Go SDK tests passed with and without race detection, and the TypeScript SDK passed strict checking. |
| Hello World `task package` | Built the separate Linux amd64 Go backend and Svelte frontend and assembled the local package. |
| `task release` | Verified the archive SHA-256, desktop entry and executable metadata. The extracted binary reported `Milo 0.0.1` and launched from a separate directory. |
| Native X11, empty profile | On Ubuntu 26.10, GTK 4.24.1 and WebKitGTK 2.52.6 under Xvfb, verified the seven Workbench regions, Action dispatch, Go Search, editor split, Settings theme, Output and Notification Center, task cancellation, Hello World installation and UI-to-Go messaging. Cancel preserved a dirty editor when closing the window. Discard allowed a clean shutdown of the active extension and host. |
| Native X11, extension permissions and UI | The disposable probe loaded Sidebar and Editor frames with opaque origins. DOM access and a Wails runtime request were blocked. The pinned child-frame guard was present, and the SDK bridge denied an ungranted notification and a foreign action reference. Removing the probe released its UI. |
| Native Wayland, installed profile | Weston 16 headless restored Settings dark mode, the editor split and tabs, and the visible panel. Hello World was installed and disabled at startup. Activation, deactivation and reactivation rendered and cleared its UI. After forced backend exit, Milo removed the contributions, exposed a diagnostic and supported reactivation. Uninstall preserved the extension data directory. The host shut down cleanly. |

The X11 smoke exposed a delayed terminal task update. Tasks now reconcile the Go snapshot while subscribed, and the cancellation smoke passed with the corrected build. Linux process-group cleanup signals the group before reaping the leader, and status frames use a compact footer width.

The release targets Linux amd64 and depends on system GTK4 and WebKitGTK 6.0. Native packages are trusted and run with the user's OS privileges. API v1 UI uses a single bundled document and transient singleton editors. Wayland smoke ran in a headless compositor. The pinned Wails CGo dependency still emits GTK X11 deprecation warnings during race compilation.

## Stage 10.1 verification

Core remains at 0.0.1. The root Go module is `github.com/pavlith/milo`, and the Workbench uses regenerated bindings. The workspace writes version 3 editor metadata and uses PaneForge for pane state. Unsupported or corrupt workspaces recover to Welcome. Settings reads the Go projection directly. Sample editors, CodeMirror, unused UI components, browser-preview paths and hidden production source maps were removed. Test fixtures cover resource editors, previews, dirty protection and persistence.

| Metric | Stage 10 | Stage 10.1 |
| --- | ---: | ---: |
| Source files | 340 | 235 |
| Source lines | 19,456 | 15,935 |
| Direct Core frontend dependencies, including development | 32 | 24 |
| Resolved Core frontend package versions in the lockfile | 180 | 163 |
| Go modules, excluding the root | 147 | 147 |
| Production JavaScript and CSS, bytes | 791,890 | 748,610 |
| Production JavaScript and CSS, gzip bytes | 221,733 | 210,033 |
| Linux amd64 executable, bytes | 14,617,792 | 11,443,040 |

Source metrics count tracked Go, TypeScript, JavaScript, Svelte and CSS files in Core, SDKs, tests and Hello World, excluding generated Wails bindings. Bundle totals exclude source maps and sum all emitted JavaScript and CSS. Gzip totals compress each file separately.

| Check | Result |
| --- | --- |
| `task verify` | Locked dependencies, bindings, Go vet, all Go packages, SDK checks and Linux build passed. Svelte reported zero errors and warnings. All 39 frontend tests passed. The final Workbench changes also passed focused frontend checks and a production rebuild. |
| `task test:race` | Passed for Core lifecycle, application and host modules under the canonical Go module path. |
| Focused native X11 smoke | On the production build, opened Welcome, checked default panes and the initial 50/50 split, opened Output and loaded Settings. Installed Hello World, opened its isolated editor via Go Search, sent a greeting through the SDK, received the notification and removed the extension. Uninstall preserved its data directory, and the window closed cleanly. |
| `task dev:x11` | Started through Wails on loopback. Reloaded successfully, and a live Svelte edit updated the title while keeping native window controls available after fixing Header listener cleanup. |

Activity entries reuse the ordered contribution store. The Workbench imports native runtime helpers directly and lazily loads the service bindings and editor and panel components. Extension discovery reads frontend entrypoint metadata and loads HTML when an active surface requests it. Tasks and the extension catalog retain snapshot reconciliation. Future optimization candidates include measuring terminal event delivery before tuning polling and profiling whether the main Workbench chunk benefits from further splitting.

## Stage 10.2 implementation — verification pending

The Workbench now has explicit split/close controls, group merge, transient maximization, automatic collapse of emptied groups, and MRU navigation. Tab scrolling, middle-click close, the open-tab menu, content-area drops and split reset improve interaction. Workspace restoration drops empty secondary groups. Search avoids duplicate editor choices; editor session creation occurs when the renderer is rendered instead of when its loader resolves.

Regression tests cover group close/move/merge, persistence, MRU, maximization and closing an empty split through the action registry. These tests have been added but not executed in the connector-only editing environment. Run `task check`, `task test`, `task build` and a focused native X11 smoke with Hello World before marking the stage completed. Verify the PaneForge split sizing, focus, maximize/restore, and drag/drop behavior in particular. Extension UI API v1 remains transient on tab switching; no iframe cache, new dependency or SDK change has been introduced.


## Stage 10.3.1 verification

The Workbench uses shared Carbon-inspired light and dark tokens, compact desktop dimensions, immediate menu and dialog feedback, and visible keyboard focus. Workbench tooltips use a 200 ms delay. Native title hints use webview timing. Indeterminate progress respects reduced motion. [Workbench UI standards](WORKBENCH.md#ui-standards)

| Check | Result |
| --- | --- |
| `task check` | Svelte reported zero errors and warnings. Go vet passed. |
| `task build` | Built the Linux amd64 production binary at `bin/milo`. |
| Focused native X11 check | Reviewed light and dark screenshots under Xvfb. Verified the 36/44/32/24 px dimensions for the Header, Activity Bar, editor tab strips and Status Bar, plus 16 px toolbar icons, 20 px activity icons and 13 px main text. Checked keyboard focus, delayed tooltip display, immediate editor menu and Settings dialog display, and theme switching. |
| Token contrast | Checked representative text, selection, button, input and focus color pairs in both palettes. |

Comprehensive testing and performance measurements are deferred to Stage 10.3.6.


## Stage 10.3.2 verification

The Header uses contribution overflow and a Customize Layout menu. Activity selection persists independently of PaneForge geometry and resumes when the owner’s contribution returns. Focus Mode hides auxiliary panes without writing their temporary visibility to storage. Reset Layout reapplies the configured pane defaults. [Workbench behavior](WORKBENCH.md#paneforge-integration)

| Check | Result |
| --- | --- |
| `task check` | Svelte reported zero errors and warnings. Go vet passed. |
| `task test` | All 49 frontend tests and all Go packages passed. The focused tests cover activity preference recovery, pane visibility and size restoration, and shortcut context and owner isolation. |
| `task build` | Built the Linux amd64 production binary at `bin/milo`. |
| Focused native X11 check | A temporary fixture added two activities, a Secondary Sidebar view and four Header Actions. At 720 px the Header fit, all four actions were available from overflow, and Customize Layout showed the shortcuts. Verified activity toggling, reactivation, selection cleanup on uninstall, pane resizing, the three shortcuts, Focus Mode restoration without storage writes, and Reset Layout. |

Comprehensive native testing and performance measurements are deferred to Stage 10.3.6.


## Stage 10.3.3 verification

The Bottom Panel saves its selected contribution and owner, restores the normal PaneForge height after maximization, and retains mounted panel state. Output follows logs only when the viewer is at the bottom. Tasks filters Go snapshots by status and serializes cancellation requests per run. The Status Bar stays 24 px high and keeps task and notification controls available alongside scrollable contributed items. [Workbench behavior](WORKBENCH.md#bottom-panel-and-status-bar)

| Check | Result |
| --- | --- |
| `task check` | Svelte reported zero errors and warnings. Go vet passed. |
| `task test` | All 55 frontend tests and all Go packages passed. The focused tests cover owner-aware panel restoration, maximization and Focus Mode, Output scroll tracking and field serialization, and task cancellation acknowledgement. |
| `task build` | Built the Linux amd64 production binary at `bin/milo`. |
| Focused native X11 check | Verified panel height restoration, divider reset, Ctrl+J, Focus Mode without geometry writes, toolbar switching, retained task filters, and Output pause and resume. A temporary extension fixture verified overflow navigation, frame retention across panel closure, fallback on deactivation, preference restoration on reactivation and cleanup on uninstall. |

Comprehensive native testing, performance measurements, and further polling and virtualization work are deferred to Stage 10.3.6.


## Stage 10.3.4 verification

Settings retains the last category and applies committed preferences through the Go projection. The Extensions dialog supports native directory selection, a manual path, and serialized owner operations. The Notification Center filters the inbox and shares the notification-toasts preference with Settings. API v1 and Core 0.0.1 remain in use. [Workbench behavior](WORKBENCH.md#system-modules)

| Check | Result |
| --- | --- |
| `task check` | The initial run caught a Svelte name collision. After correction, `task frontend:check` reported zero errors and warnings, and `task go:vet` passed. |
| `task test` | All 62 frontend tests and all Go packages passed. The added coverage exercises category persistence and highlighting, owner operation guards, stale refresh results, notification filters, and toast suppression and deduplication. |
| `task build` | Built the Linux amd64 executable and rebuilt it after correcting stale command availability when a dialog closed. |
| Focused Chromium check | With simulated Wails responses, verified highlighted search, category restoration, immediate theme changes, the shared Do Not Disturb setting, toast dismissal, continued inbox delivery, severity filtering, and the directory chooser request and returned path. |

Comprehensive native testing and performance measurements are deferred to Stage 10.3.6.


## Stage 10.3.5 implementation — verification pending

The existing fuzzy matcher, bounded owner-scoped command history and function-key binding model are integrated into the Workbench. Built-in providers rank matches; extension providers retain their own search semantics and cancellation. The Command Center highlights matches, groups commands and remembers successful listed argument-free invocations from the center. Type `?` in Search or select Keyboard Shortcuts in the Command Palette for a read-only searchable reference. Ctrl+1/2 focuses an existing editor group, restoring a maximized Bottom Panel if necessary. F6/Shift+F6 cycles available host regions, including the focused editor group, without opening hidden panes. Host keyboard shortcuts do not cross the isolated extension iframe boundary.

Focused regression tests cover fuzzy matching, history, function keys, region order, live context revalidation and owner-aware result deduplication. The connector editing environment cannot run the repository's pinned Go/Node/pnpm/Wails toolchain or native smoke tests. Run `task check`, `task test`, `task build` and focused native X11 checks of keyboard navigation, Command Center and repeated Settings opening before marking this stage completed. Comprehensive Wayland and performance verification remain in Stage 10.3.6.


## Stage 10.3.6.1 implementation — native verification pending

[Performance measurement and background policy](PERFORMANCE.md). Baseline instrumentation commit: `87c94b1` (before the polling changes). Tasks reconcile every 1 second while active and 15 seconds while idle. Revision gaps trigger immediate reconciliation, with bounded exponential retry on stalled or failed reads. Unchanged revisions are not published. Extension catalog polling stops when inactive and healthy, uses 5 seconds with the manager open and 10 seconds when closed with live sessions, and suppresses identical catalog publications while preserving lifecycle reconciliation.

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

[Linux CI workflow](../.github/workflows/ci-linux.yml) verifies pushes and pull requests targeting dev/main on a GitHub-hosted Ubuntu 24.04 amd64 runner. The toolchain uses Go 1.27.3, the repository Node version and pnpm package-manager pin, Task v3.54.0 and the Wails CLI version from go.mod. Go modules and both pnpm lockfiles are cached. Linux development packages include GTK4, WebKitGTK 6.0 and desktop-file-utils.

The workflow runs the existing Taskfile verification, checks generated bindings for drift, runs host and SDK race tests, packages the independent Hello World extension and packages the verified production binary without a second production build. It checks archive checksums, the executable version and user-local installation in a temporary profile. Successful runs upload the Core archive, SHA-256, build-size metrics and a separate Hello World archive (retaining executable permissions).

[Release workflow](../.github/workflows/release-linux.yml) reuses the same verification on manual dispatch or version-tag push. Manual dispatch only creates artifacts. Publication requires a matching vMAJOR.MINOR.PATCH tag on a commit reachable from main and a successful build. Only the publish job receives contents-write permission. No tag, release, branch merge, required status check or repository setting was created or changed by this stage.

The workflow files and Taskfile changes were committed to dev. At initial inspection GitHub returned no run for the workflow-introduction commit. Subsequent [Linux CI #47057512794](https://github.com/pavlith/milo/actions/runs/47057512794) passed on 2026-12-03. Tagged release publication remains unverified. GUI startup, icon matching and interactive X11/Wayland smoke tests are not covered by this headless workflow and remain Stage 10.3.6.6 requirements.


### Debian package delivery

Linux release packaging now produces `milo_VERSION_amd64.deb` alongside the portable tar.gz, using the same validated binary and license staging directory. Debian packaging uses dpkg-deb and dpkg-shlibdeps (dpkg-dev required), explicit GTK4/WebKitGTK 6.0 and hicolor runtime dependencies, a system desktop entry and both icon sizes. CI verifies checksums, package metadata and installation/removal through APT on Ubuntu 24.04. Tagged releases include both formats and their checksums. No package is published or installed on the user's system by this change. CI execution and cross-distribution compatibility remain to be verified.


## Stage 10.3.6.5.1 implementation — refactored CI verification pending

See [CI/CD](CI.md). Renamed three workflows, extracted shared toolchain installation, introduced .go-version, moved package validation to scripts and Taskfile, and split quick dev checks from full main/manual/release checks. Linux retains DEB and portable tar.gz delivery, Android retains test-signed arm64 APK delivery, and the example archive now uses its own manifest version. Reports are separate from installable package artifacts. Existing public development commands, pinned tools, Linux and Android application IDs, and test-signing behavior remain unchanged. Documentation-only pushes are filtered, while all PRs retain checks.

The original successful runs remain historical verification, not proof of the new workflow. Refactored Linux/Android CI and full mode must be verified; no release was published, no branch protection changed, and no timing improvement is claimed yet.

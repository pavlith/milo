# Implementation roadmap

[Documentation index](README.md) · [Stage details](stages/)

## Active work

- [DS02 — Centralized Core Data Architecture](stages/desktop/data.md#ds02--centralized-core-data-architecture) brings Knowledge, Agent account metadata and Audio models under Data. The host manages native schemas, dynamic collections and scoped backups. [DS03](stages/desktop/data.md#ds03--plugin-data-sdk-and-schema-registration) adds plugin schema registration, namespaces and permissions. [DS04](stages/plugins/pages.md#ds04--pages-storage) moves Pages to a Data-managed native repository. DS05 and Drive development are on hold. Pages is the only active plugin. Drive, Contacts, Projects, Calendar and Mail retain their existing storage.

- [DS06–DS09 — Data Platform](stages/desktop/data.md#ds06ds09--data-platform) are in progress. Federated resource search, managed snapshot restore, paired collection replication over TLS, and the typed Explorer filters and calendar have working implementations. The stage record lists the remaining provider, full-profile, Pages sync and Explorer work.

- IDE16–IDE25 consolidated Milo Desktop and standalone Workbench onto shared shell, contribution, editor, command, appearance and layout implementations. Linux verification, 97 IDE unit tests, 16 Chromium scenarios and isolated package acceptance passed. Interactive native and provider acceptance remain pending. [IDE25 handoff](stages/desktop/ide.md#current-handoff--ide25-consolidation-and-release-hardening)

- AR01 reorganizes the repository into Go services and TypeScript workspace packages while preserving plugin contracts and native host behavior. The inventory and migration design are recorded; relocation and verification are pending. [Repository architecture migration](stages/desktop/repository-architecture.md)

- Pages workspace P01–P12 builds on the Documents and Editor foundations. P01b.4–P01b.5 add nested sibling block operations and schema-checked drag between containers; P01d.2 adds revision-checked refresh of clean open pages after external changes, preserving concurrent drafts; P01d.3–P01d.6 add revision-pinned undo/redo of the latest cross-page block transfer, including nested blocks and their original container positions. P03 includes collection templates, canonical record discovery and saved-view navigation. The dialog routing follow-up passed automated host, frontend and SDK checks; manual Linux acceptance remains pending. [Pages workspace roadmap](stages/plugins/pages.md) P04a–P04k adds the unified Primary Sidebar, ordered tree, inline rename, paginated favorites, persisted navigation and recoverable trash. [Sidebar stage](stages/plugins/pages-sidebar.md)

- AU04–AU06 add the Desktop Audio module, profile preferences, voice turns in the shared AI Assistant and managed local Whisper models. AU00 and AU07 cover regression and delivery checks. See [Audio](stages/desktop/audio.md) for completed checks and remaining physical-device and provider acceptance.

- LC12a–LC12h extend the LC11 approval pipeline with bounded multi-passage
  retrieval, local Drive text extraction, collection/record projections,
  query-aware FTS5, graph-aware context assembly, budget tracking and
  historical source exploration. Regression coverage is added; full Linux
  CI and interactive acceptance remain pending. [Knowledge](stages/desktop/knowledge.md#lc12--advanced-knowledge-retrieval) · [AI Assistant](stages/desktop/agent.md#lc12g--historical-source-explorer)
- LC13 consolidates provider fragments, context limits, citation navigation,
  SQLite release baselines, workspace dependencies, pickers and editor
  contracts. Review the [stage report](stages/desktop/lc13.md) for verification
  and remaining desktop acceptance before LC14.

- D02a adds durable text-block IDs and a transactional identity catalog to Documents, with legacy backfill and metadata-only block resolution. Graph relations and block navigation remain D02b. [Documents stage](stages/desktop/documents.md#d02a--persistent-text-block-identities)

- D01b.2 adds the independent Documents Linux manifest, sidebar and Huly editor, bounded transfer client and packaging with Huly source notices. Build and native acceptance pending. [Documents stage](stages/desktop/documents.md)

- D01b.1 adds bounded document read/write transfers and independent SDK subprocess handlers. Manifest, Huly UI and packaging remain D01b.2. [Documents stage](stages/desktop/documents.md#d01b1-bounded-sdk-transport)

- D01a adds the independent Documents backend, versioned JSON validation, revision-checked SQLite persistence, metadata pagination and a minimal Knowledge lookup. Bounded IPC and the Huly editor surface remain D01b. [Documents stage](stages/desktop/documents.md)

- E01b.2b adds localized slash-command matching, keyboard selection and guarded Tiptap transactions in the development editor. Browser acceptance and production distribution remain pending. [Editor foundation](stages/desktop/editor.md#e01b2b--slash-commands)

- E01b.2a adds explicit text-block identity allocation, JSON-preserved block IDs and inert canonical resource references in the Huly editor playground. Full editing identity semantics and native acceptance remain pending. [Editor foundation](stages/desktop/editor.md#e01b2a--addressable-text-blocks-and-resource-references)

- E01b.1 adds the isolated EPL-2.0 Huly TextEditor port, local Tiptap 2.26.3 kit and development playground consumer. Frozen-lockfile, browser and full Linux verification pending. [Editor foundation](stages/desktop/editor.md#e01b1--local-huly-port)

- E01a adds the shared editor document and engine lifecycle contracts, with bounded Tiptap JSON transport and a pinned Huly extraction plan. Runtime Huly integration remains E01b. [Editor foundation](stages/desktop/editor.md)

- K03c.2 adds search-based resource selection and live verification of indexed backlinks in the Knowledge inspector. Verification pending. [Knowledge foundation](stages/desktop/knowledge.md#k03c2--resource-discovery-and-verified-backlinks)

- K03c.1 adds a trusted Desktop Knowledge inspector with explicit resource selection, local live outgoing snapshots and refresh of indexed links. Backlink verification and discovery remain follow-ups; verification pending. [Knowledge foundation](stages/desktop/knowledge.md#k03c1--desktop-resource-inspector)

- K03b.2 adds on-demand outgoing task relation snapshots, Contacts/Mail/local Drive resource providers and bounded native reconciliation. No automatic index scan or UI/AI disclosure; verification pending. [Knowledge foundation](stages/desktop/knowledge.md#k03b2--domain-relation-snapshots)

- K03b.1 connects Knowledge provider leases to the Desktop plugin host and adds a host-only resource lookup in My Tasks. Trusted callers can refresh one projection and reconcile authoritative deletion; relation snapshots, cross-plugin links and UI remain later work. Verification pending. [Knowledge foundation](stages/desktop/knowledge.md#k03b1--host-provider-adapter)

- K03a adds directed relations, reverse lookup, bounded cursor pagination and cascading projection deletion to Knowledge. Plugin adapters and reconciliation remain K03b; verification pending. [Knowledge foundation](stages/desktop/knowledge.md#k03a--directed-relations-and-backlinks)

- K02 adds the Desktop Knowledge module, private SQLite projections and trusted owner-scoped provider leases. Plugin bridge, indexing, relations and AI access remain later work. Verification pending. [Knowledge foundation](stages/desktop/knowledge.md#k02--native-storage-and-provider-leases)

- K01 adds a stable owner/type/id resource identity to both SDKs without changing API v1 or plugin storage. Contract verification pending. [Knowledge foundation](stages/desktop/knowledge.md)

- AI05 introduces a native Sign in with ChatGPT provider, separate accounts, model catalog and public Responses API streaming alongside the existing API provider. Linux live OAuth and inference acceptance pending. [AI assistant](stages/desktop/agent.md#ai05--chatgpt-plan-provider-initial-linux-implementation)

- AI04 adds bounded provider SSE streaming, cumulative Wails IPC snapshots, partial-response display and cancellation. Tool proposals still require a complete validated reply. Verification pending. [AI assistant](stages/desktop/agent.md#ai04--streaming-through-wails)

- AI03 introduces Ask / Plan / Agent with a mode-specific Go tool allowlist, structured read-only plan cards and an editable handoff draft. Tool permissions and confirmations remain enforced. Verification pending. [AI assistant](stages/desktop/agent.md#ai03--ask--plan--agent)

- AI02 integrates upstream shadcn-svelte Message, Bubble and Trace primitives and adapted Chat, Prompt Input, Confirmation and Tool patterns in the shared UI package. No runtime or dependency migration. New frontend/CI and visual acceptance pending. [AI assistant](stages/desktop/agent.md#ai02--shared-ai-elements)

- AI01 adds the optional Desktop AI Assistant, Chat/Agent modes, approved workspace search and registered action execution, and an insert-only My Tasks tool. Implementation in progress; provider, build and native acceptance pending. [AI assistant](stages/desktop/agent.md)

On Linux amd64, `task dev:x11` builds and activates only Pages. The development catalog is isolated from installed packages. The plugin host test covers activation and preservation of the installed catalog.

- UI01–UI02 implemented the shared UI inventory, tokens, density and plugin appearance contract. `task ai:check`, the Workbench and Mail frontend builds, and a Chromium smoke for density, focus, appearance and reduced motion passed. Native platform acceptance belongs to UI08. [Design system](DESIGN_SYSTEM.md)
- Desktop 10.3.6 covers final cleanup, measurements and native X11/Wayland regression. Implemented increments with pending checks are listed below.
- Linux Desktop is the active target. Android development and parity work are frozen. Android CI remains available through manual dispatch. [Android foundation](MOBILE.md)
- CT01–CT06 refine Contacts on Linux, including modal forms, Header search and the shared Sidebar action standard. The broader WUI cycle is paused during Contacts acceptance. [Contacts stage](stages/plugins/contact.md) · [WUI stage](stages/desktop/workbench.md#workbench-ui-consolidation)
- Mail 11.2 verifies IMAP account setup and manual Inbox sync on Linux. Stage 11.3 extends folder browsing and adds local search. [Mail stages](stages/plugins/mail.md)

## Shared UI

[DataTable column management](PLUGINS.md#configurable-table-columns) is available in Contacts on Linux. People, organizations, all contacts, favorites and each group have independent layouts. The shared checks, Workbench build and Contacts package validation passed. Chromium covered English and Russian, both themes, selection, sorting and query counts. A Linux production build under Xvfb verified dragging, keyboard movement, reset and restoration after a full restart. Screen reader acceptance remains pending.

UI04 composites and collection improvements are implemented. UI04.1 consolidates editor and picker feedback, pagination retry, native confirmation and addresses frontend diagnostics from `1192b62`. Linux amd64 and Android arm64 CI passed on `4d8cdc5`; native interaction acceptance remains pending. UI04.2 adopts FormField in Mail connection forms, Contacts and My Tasks editors, SettingsGroup/SettingsRow in Mail settings, and removes duplicated form styling. Linux amd64 and Android arm64 CI passed on `7c7987b`. UI04.3 adds pagination and focus regressions, composite export/consumer checks and design-system documentation. Linux and Android CI passed on the later `7b57936` revision; native/browser interaction checks remain pending.


Desktop settings/dialog follow-up: regular contributed editors keep a stable viewport and scroll only the form body; compact dialogs retain preferred-height sizing. Contacts channel focus, shared settings and plugin-management layouts, and retryable mutation feedback are implemented. The frontend suite (194 tests), Svelte diagnostics, TypeScript SDK check, localization validation, and all four first-party frontend builds passed. Chromium smoke checks exercised the bundled Contacts iframe (16 channels, resize and focus) and the Workbench settings dialog with service fixtures (narrow layout and failure/retry). Native Linux verification and the remaining Mail settings UX and plugin-page search improvements are pending. Android remains frozen.


Contacts Desktop resource dialogs: opening contacts and organizations via list, search or integrations now targets the shared modal; edit and duplicate comparison remain within the same surface. Read-only and form footers share scroll ownership and error feedback. Capability routes accept owned dialog actions, and clean modal-to-editor integration handoffs preserve modal isolation. The bundled mobile open action retains its editor. All 197 frontend tests, frontend type checks, Workbench and Contacts frontend builds and localization validation passed. Chromium smoke covered the bundled detail, create and compact group dialogs (including 16 channels, edit/discard/save and merge failure/retry, and Russian compact-group feedback) with simulated services; native Linux runtime and Go checks remain pending.

| Stage | Scope | Status |
| --- | --- | --- |
| UI03 | Package Restructuring & UI Primitives Consolidation | Completed. Workbench and five standalone packages built, SDK and frontend checks passed |
| UI04 | Composite Components & View System | Implementation and Linux/Android CI complete; browser and native interaction acceptance pending. See [Design system](DESIGN_SYSTEM.md#shared-compositions-and-views). |
| UI05 | Workbench Architecture & UX | In progress: UI05.1 source layers and UI05.2–UI05.3 shared chrome actions, non-wrapping toolbars, navigation and responsive Header overflow, and UI05.4 editor toolbar, visual-order keyboard navigation, focus recovery and Command Center feedback, and UI05.5 shared Desktop/Android settings schema controls and search implemented. Native theme migration, plugin contributions and persistence remain platform-owned. Final CI and interaction verification pending; intermediate runs are deferred until UI08. |
| UI06 | Plugins Architecture & UI Unification | In progress: UI06.1 documents and tests the common first-party plugin layout; UI06.2 adopts shared forms, toolbar and feedback in Mail composer, reader and connection adapters. UI06.3–UI06.5 consolidate Contacts groups and editor, Drive transfer and version views, and My Tasks editor. UI06.6 consolidates remaining Mail settings and folder picker, Contacts avatar form and shared connection feedback across four first-party plugins on Desktop/Android, and adds regression coverage. Implementation pass complete; full build, runtime and remaining CSS audit deferred to UI08. Intermediate CI is deferred by request; use the Linux verification path in UI08. |
| UI07 | Mobile & Responsive Consolidation | Implementation pass complete: shared SearchInput, active destination visibility, viewport and keyboard metrics, narrow/tablet layout and touch targets, native overlay cancellation and safe-area-aware sheets, plus regression contracts. Device, orientation, accessibility and browser acceptance remain pending until UI08. |
| UI08 | Performance, Playground & Verification | In progress: UI08.1 adds a standalone development playground with themes, densities, width presets, shared components and a 1,000-row fixture. UI08.2 extends performance reports with JS/CSS totals and comparison tooling. UI08.3 consolidates select styles, toolbar wrapping and board focus, and adds token contrast and source-contract tests. UI08.4 starts the consolidated Linux and Android CI on the current implementation batch. UI08.5 addresses failures; browser/native acceptance and actual performance measurements remain pending. See [Design system](DESIGN_SYSTEM.md#development-playground-and-ui08-acceptance). |
| A09 | [Core Independence and Plugin Architecture](stages/plugins/core-independence.md) | Implemented. Local Linux and Android builds, 202 frontend tests, SDK validation and standalone package smoke passed. See the stage for verification and upgrade details. |

UI03 passed `task ai:check`, including 170 frontend tests, localization, SDK checks and independent plugin checks. The Workbench build covered the trusted Android frontend imports. Mail, Contacts, Drive, My Tasks and Hello World built and passed package validation. Chromium covered keyboard search clearing and focus return, native form bindings, disabled and loading states, touch sizes, dark appearance and reduced motion.

On equivalent local Workbench builds, `task perf` measured 87 assets in both revisions. Raw size went from 1,175,449 to 1,140,021 bytes, and gzip size went from 365,459 to 357,089 bytes. Native acceptance and runtime profiling are tracked in UI08.

## Architecture alignment (A01–A08)

Huly Platform is an architectural reference, not a runtime dependency. Preserve Milo's Go/Wails runtime, Svelte 5 Workbench, isolated Linux plugin packages and trusted Android bundles. Complete A01–A02 before extracting new shared UI or presentation packages.

| Stage | Scope | Status | Depends on |
| --- | --- | --- | --- |
| A01 | Repository and internal naming alignment | Completed; public protocol names retained intentionally | — |
| A02 | Root pnpm workspace and dependency resolution | Completed; Linux and Android CI passed on 7e000e7 | A01 |
| A03 | Shared shadcn-svelte UI library | Completed; shared theme and UI groups extracted | A02 |
| A04 | Platform and plugin runtime consolidation | Shared registries, owned clients and bundled host adapters implemented | A02 |
| A05 | Shared Workbench extraction | Implemented and verified on Linux and Android through 5d0aba2 | A03, A04 |
| A06 | Model and presentation primitives | Shared collection views, cancellable pagination and typed board implemented | A04, A05 |
| A07 | Mail plugin migration to shared primitives | Accounts, folders, messages and drafts use shared list or pagination primitives | A06 |
| A08 | Consolidation, cleanup and Linux/Android verification | Linux and Android arm64 CI passed. Device acceptance pending | A07 |

The shared packages use `pkgs/`. P01–P02 package work overlaps A03–A05. Linux and Android CI passed on `5d0aba2`, which includes the direct-export migration. [Package architecture](PACKAGES.md) · [Linux CI](https://github.com/pavlith/milo/actions/runs/47238472808) · [Android CI](https://github.com/pavlith/milo/actions/runs/47238472813)

For the A07 draft migration, the local Workbench build, standalone Mail package and frontend tests passed. A Chrome smoke test covered failed load and retry, pagination, stale responses, revision refresh and opening a draft in the desktop and mobile layouts. Native acceptance of this increment is pending.

The consolidation passed `task linux:verify`, including 168 frontend tests, localization, Go and SDK checks, the Linux host and four standalone packages. `task ci:hello-world` built the independent example, and `task linux:verify-package` validated the Linux release archives. A Chromium run loaded the packaged My Tasks surface and moved a card between columns using its real Go backend. On `6177357`, CI built the Linux packages and an Android arm64 test APK. The downloaded APK passed its SHA-256 and archive integrity checks. [Linux CI](https://github.com/pavlith/milo/actions/runs/47448014975) · [Android CI](https://github.com/pavlith/milo/actions/runs/47448015025)

## Platform stages

| Stage | Scope | Status |
| --- | --- | --- |
| A | [Huly adaptation and Contacts](stages/plugins/contact.md) | Implemented. Native device acceptance pending |
| B | Calendar | Planned |
| C | [Tasks & Kanban](stages/plugins/drive-tasks.md#my-tasks) | Local tasks and status board implemented. Native acceptance pending |
| D | Editor & Media | [Drive available](stages/plugins/drive-tasks.md#drive). Shared editor and media work remains planned |
| E | Mail consolidation | Planned |
| F | Unified Inbox | Planned |
| G | Final platform consolidation | Planned |

## Desktop

Stages 00–10.1, including 01.1, make up Core MVP. Its mandatory modules are `settings`, `notify`, `logger`, `task`, `search`, `action` and `plugins`. Mail, Contacts and Calendar are independent follow-up plugins. Public third-party distribution depends on the isolation and trust requirements in Stage 12.

| Stage | Scope | Status | Depends on |
| --- | --- | --- | --- |
| 00 | [Slicer workbench extraction](stages/desktop/core.md#stage-00-verification) | Completed | — |
| 01 | [Go + Wails 3 host](stages/desktop/core.md#stage-01-detail--native-linux-host) | Completed | 00 |
| 01.1 | [Milo rebrand and architecture consolidation](stages/desktop/core.md#stage-011-verification) | Completed | 01 |
| 02 | [Seven-region Workbench and unified Header](stages/desktop/core.md#stage-02-verification) | Completed | 00, 01.1 |
| 03 | [Tabs/editor groups](stages/desktop/core.md#stage-03-verification) | Completed | 02 |
| 04 | [Module lifecycle and registry](stages/desktop/core.md#stage-04-verification) | Completed | 01.1 |
| 05 | [Settings, Notify, Logger & Task](stages/desktop/core.md#stage-05-verification) | Completed | 04 |
| 06 | [Action, Search and Command Palette](stages/desktop/core.md#stage-06-verification) | Completed | 05 |
| 07 | [Contribution registry](stages/desktop/core.md#stage-07-verification) | Completed | 03, 06 |
| 08 | [SDK and plugin host](stages/desktop/core.md#stage-08-verification) | Completed | 07 |
| 09 | [Independent Hello World plugin](stages/desktop/core.md#stage-09-verification) | Completed | 08 |
| 10 | [Core 0.0.1](stages/desktop/core.md#stage-10-verification) | Completed | 00–09 |
| 10.1 | [Legacy cleanup and optimization](stages/desktop/core.md#stage-101-verification) | Completed | 10 |
| 10.2 | [Workbench UX and editor optimization](stages/desktop/workbench.md#stage-102-implementation--verification-pending) | Implemented; verification pending | 10.1 |
| 10.3.1 | [Design system and UI responsiveness](stages/desktop/workbench.md#stage-1031-verification) | Completed | 10.1 |
| 10.3.2 | [Header, Activity Bar and layout management](stages/desktop/workbench.md#stage-1032-verification) | Completed | 10.3.1 |
| 10.3.3 | [Bottom Panel, Output, Tasks and Status Bar](stages/desktop/workbench.md#stage-1033-verification) | Completed | 05, 10.3.2 |
| 10.3.4 | [Settings, Plugins and Notification Center](stages/desktop/workbench.md#stage-1034-verification) | Completed | 08, 10.3.1 |
| 10.3.5 | [Command Center and keyboard navigation](stages/desktop/workbench.md#stage-1035-implementation--verification-pending) | Implemented; verification pending | 06, 10.3.2 |
| 10.3.6 | [Performance, final cleanup and verification](stages/desktop/delivery.md#acceptance-criteria) | In progress | 10.2, 10.3.1–10.3.5 |
| 10.3.6.1 | [Baseline and background performance](stages/desktop/delivery.md#stage-10361-implementation--native-verification-pending) | Implemented; native verification pending | 10.1 |
| 10.3.6.2 | [Frontend and rendering optimization](stages/desktop/delivery.md#stage-10362-implementation--native-verification-pending) | Implemented; native verification pending | 10.3.6.1 |
| 10.3.6.3 | [Legacy and dependency cleanup](stages/desktop/delivery.md#stage-10363-implementation--verification-pending) | Implemented; verification pending | 10.1 |
| 10.3.6.4 | [Linux desktop integration](stages/desktop/delivery.md#stage-10364-implementation--native-verification-pending) | Implemented; native verification pending | 10 |
| 10.3.6.5 | [GitHub Actions & CI/CD](stages/desktop/delivery.md#stage-10365-implementation--first-ci-run-pending) | Implemented; Linux CI passed | 10, 10.3.6.4 |
| 10.3.6.5.1 | [CI/CD consolidation and artifact standardization](stages/desktop/delivery.md#stage-103651-implementation--refactored-ci-verification-pending) | Implemented; refactored CI verification pending | 10.3.6.5 |
| 10.3.6.6 | [Final verification and Mail readiness](stages/desktop/delivery.md#acceptance-criteria) | Planned | 10.3.6.1–10.3.6.5.1 |
| 11 | [Cross-platform Mail plugin](stages/plugins/mail.md) | 11.2 complete. Account setup and manual IMAP Inbox sync verified on Linux X11 and an Android 16 emulator. Physical-device acceptance frozen | 10.3.6.6, 08 |
| 12 | [Marketplace and public distribution](stages/desktop/delivery.md#acceptance-criteria) | Planned | 08 |

## Mobile Foundation (parallel roadmap)

| Stage | Scope | Status | Depends on |
| --- | --- | --- | --- |
| M01 | [Android Bootstrap & APK Proof of Concept](stages/mobile/bootstrap.md) | Completed (ARM64 CI and owner-reported phone smoke) | 01 |
| M02 | [Shared Workbench Runtime](stages/mobile/shared-workbench.md) | Implemented; Linux/Android CI passed, native regression pending | M01 |
| M02.1 | [Shared registry graph and shell-owned initialization](stages/mobile/shared-workbench.md) | Implemented; Linux/Android CI passed, phone regression pending | M01 |
| M02.2 | [Shared contribution and runtime lifecycle](stages/mobile/shared-workbench.md#m022--contribution-and-runtime-lifecycle) | Implemented; Linux/Android CI passed, native regression pending | M02.1 |
| M02.3 | [Shared search and navigation contracts](stages/mobile/shared-workbench.md#m023--shared-search-and-navigation) | Implemented; Linux/Android CI passed, native regression pending | M02.2 |
| M02.4 | [Runtime parity and verification](stages/mobile/shared-workbench.md#m024--runtime-parity-and-verification) | Implemented; Linux/Android CI passed, native regression pending | M02.3 |
| M03 | [Platform Abstraction Layer](stages/mobile/platform-abstraction.md) | Implemented; Linux/Android CI passed, native regression pending | M02 |
| M04 | [Mobile Design System](stages/mobile/design-system.md) | Implemented; Linux/Android CI and browser smoke passed, native regression pending | M03 |
| M05 | [Mobile Workbench & Navigation](stages/mobile/mobile-workbench.md) | Implemented; Linux/Android CI and browser smoke passed, native regression pending | M03, M04 |
| M06 | [System Module Mobile UI](stages/mobile/system-modules.md) | Implemented; Linux/Android CI and browser smoke passed, native Android verification pending | M03–M05 |
| M07 | [Mobile Plugin Runtime](stages/mobile/plugin-runtime.md) | Implemented; Linux/Android regression CI passed, device acceptance pending | M06 |
| M08 | [Android Native Integration](stages/mobile/native-integration.md) | Implemented for supported capabilities; lifecycle regression CI passed, device acceptance pending | M03, M07 |
| M09 | [Performance & Verification](stages/mobile/performance-verification.md) | Implemented; Linux CI and Android tests passed; device metrics pending | M05–M08 |
| M10 | [Android Core 0.0.1](stages/mobile/android-core.md) | Package CI and Android 16 emulator smoke passed. Physical-device acceptance pending | M09 |

## Developer experience

| Stage | Scope | Status | Depends on |
| --- | --- | --- | --- |
| DX01 | [Codex & Developer Experience Optimization](stages/desktop/dx01.md) | Completed | — |

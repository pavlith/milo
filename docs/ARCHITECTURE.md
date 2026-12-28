# Milo architecture

## Desktop host

- `main.go` starts the native application. `desktop/` composes the window and the `Host` Wails service. Wails runs startup and shutdown hooks, serves embedded production assets, and uses the loopback Vite dev server during development.
- The mounted Workbench invokes the generated `WorkbenchReady` binding. The binding acknowledges Workbench readiness so the host can deliver any pending close request. Generated TypeScript lives in `frontend/bindings/`. The host uses Go `slog` for lifecycle messages.
- `core/` resolves Linux application paths under the XDG config, data and cache roots with the `milo-platform` suffix. It resolves paths without creating directories. GTK uses `io.github.pavlith.milo.platform` for desktop integration, and WebKit uses that identifier for its Linux data and cache profile.
- `frontend/` composes the desktop Workbench from `@pavlith/ide` and Milo host adapters. The root pnpm workspace includes the Workbench, TypeScript SDK and first-party plugins; the root lockfile pins their dependencies. The shell renders seven regions and supports nested editor groups. The unified Header hosts the application menu, Command Center and layout and window controls. LayoutRuntime persists shell geometry in the WebKit profile under `milo.workbench.layout.v1`. The recursive PaneForge renderer measures sizes for the runtime and EditorManager. Workbench storage version 3 retains validated editor group and tab metadata. [App Shell](WORKBENCH.md#app-shell)
- On Linux the host configures Wails frameless mode and exposes its choice through Wails flags. The Header uses platform window controls and observes native maximize/restore events. System decorations are available as a launch option. [Unified Header](WORKBENCH.md#unified-header)
- The local typed Menu Registry owns application menu composition. Items reference the same actions as the palette, keyboard shortcuts and Workbench controls. [Menu Registry](WORKBENCH.md#menu-registry)
- The typed Editor Registry resolves owner-scoped editor types and lazily imports Svelte renderers. The Editor Manager owns tab instances, independent group state, transient maximization, MRU navigation and editor sessions. It collapses groups emptied by close or move and supports merging without disposal. Svelte mounts the active renderer in each group and creates its session when the renderer is rendered. A single Workbench dialog handles dirty close decisions and lifecycle failures. [Editor contracts](WORKBENCH.md#tab-and-editor-model)
- Wails intercepts native close and application quit. The host sends a scoped close request to the live Workbench and resumes close after the editor manager approves it. The editor layout stays available for workspace restoration. [Dirty-state lifecycle](WORKBENCH.md#dirty-state-and-close)

## Shared frontend packages

Linux Desktop is the active architecture and verification target. The Android foundation is frozen and retained in the repository. [Platform status](MOBILE.md)

Shared frontend packages expose functional entrypoints. Editor owns the Tiptap document contract, identities and rich-text surface. Theme owns colors, foundation and density tokens and the appearance allowlist. UI groups native form controls, Bits UI widgets, settings and feedback by function. View owns keyed collections, typed presentation and generic state, including cancellable cursor pagination. IDE owns the host-neutral runtime, contributions, editor lifecycle, actions, menus, search and shell components. The Workbench package supplies Milo adapters and retains the frozen mobile shell. Package code receives platform services through explicit contracts. The desktop layout composes Workbench parts, and the two sidebars render the same view model from the contribution registry. [View containers](WORKBENCH.md#view-containers)

`frontend/` composes the desktop and Android shells and owns native adapters, service-specific screens and translation dictionaries. Both shells load shared theme and control styles in the host document. Desktop plugin frames bundle their own styles and receive validated appearance through the SDK. Android trusted bundles share host styles while retaining their domain UI and platform adapters. The public TypeScript SDK keeps its v1 paths and delegates primitive rendering to UI. See [package architecture](PACKAGES.md).

## Platform boundaries

The frontend composition root selects the density for each platform. Trusted Android plugins inherit it from the document. Isolated Linux frames receive resolved appearance through the existing SDK channel and apply the shared token allowlist inside their own document. [Design system](DESIGN_SYSTEM.md)

| Layer | Responsibility |
| --- | --- |
| Core | Bootstrap, platform paths, service lifecycle, registration infrastructure, IPC and plugin supervision |
| Modules | Trusted system services and their Workbench contributions |
| Plugins | Domain logic, storage and UI distributed as Linux packages or Android APK bundles |
| Workbench | Svelte rendering, layout, tabs, reactive UI state, keyboard interaction, themes and translations |
| SDK | Versioned public schemas, protocol and clients for capability-scoped plugin access |

Go owns system services, background operations, persistent application data and plugin supervision. Use standard Go facilities and official Wails services where they fit. Wails 3 owns native desktop integration, lifecycle hooks, service registration, generated bindings and frontend event delivery. Reuse Wails facilities before adding infrastructure, and use one authoritative implementation for each system module.

The trusted Workbench calls a small typed Wails bridge and receives scoped events. A module may expose Go operations through that bridge and contribute a Svelte view. Untrusted plugin UI must never receive privileged Wails bindings. The plugin host mediates SDK calls and UI messages using session identity and capabilities. SDK clients depend on public contracts without importing host internals or generated Wails bindings. [Plugin boundary](PLUGINS.md)

Built-in service code lives in `services/`. Notifications live in `services/notify/` and the plugin host in `services/plugins/`. Public plugin contracts and clients live in `sdk/`. The standalone Go SDK has its own module and checkout-local consumers use a module replacement. First-party plugins live in `plugins/` and produce isolated plugin packages through `build/plugins/`. The Android host registers their bundled Go backends through `mobile/bundled/` and the Workbench registers their trusted mobile surfaces.

## Built-in module lifecycle

Each native host creates one `core/lifecycle.Manager` through `services/system`.
The first Wails service starts the graph with the application context and
shuts it down with a fresh five-second deadline. The manager validates the
graph, starts modules in dependency order and rolls back partial startup
with owner-scoped resource disposal. Desktop adds Plugins before
startup. Approved Desktop close routes through the Workbench's dirty-editor
decision before Wails calls the host shutdown hook.
[Module lifecycle](MODULES.md#common-lifecycle)

## System module data and events

The shared graph registers Settings, Logger, Notify, Task, Action and Search.
Logger depends on Settings and Action. Task depends on Logger, Notify and
Search. Each module exposes its Go Workbench facade through generated Wails
bindings. Task execution, notification publication and log production stay
inside Go. [Module APIs](MODULES.md#implemented-services)

Settings uses versioned JSON in each host's configuration location. Knowledge and the five domain plugins use private SQLite databases with release schema baselines, transactional migrations, foreign keys and WAL. Earlier incompatible versions fail at open. [Storage baselines](stages/desktop/lc13.md#sqlite-baselines) Logger,
Notify and Task retain bounded histories in memory. Each mounted Workbench
shares one projection per data service. Projections subscribe before
requesting a snapshot, apply consecutive revisions and recover gaps through a
snapshot with bounded retry backoff. Both hosts send module events through the
Workbench window's bounded Wails queue. Tasks supplement events with
adaptive snapshot reconciliation. Output releases its subscription when
hidden. [Background policy](PERFORMANCE.md#background-policy)

### Desktop Audio

The Desktop lifecycle graph starts Audio after Settings and Task. Audio owns provider capabilities, credentials, bounded speech operations, streaming sessions and model downloads. The trusted Workbench owns microphone permission, device routing and playback. AI Assistant receives voice transcripts through its existing completion path, so chat history, context receipts and confirmations work the same way for both input modes. [Audio stage](stages/desktop/audio.md)

## Action and Search boundary

A Workbench action is either a local handler or a projection of registered Go metadata. Local layout, tab and dialog changes run in Svelte through the same dispatcher used by menu items and keyboard shortcuts. Go handlers run via generated Wails methods with cancellable contexts. Each side validates data and checks the context and ownership rules available at its boundary. Go receives action IDs, arguments and Workbench context flags. Trusted host services independently enforce their own state and data constraints.

Search providers run independently. The Workbench merges results as each local provider or Go call completes. It preserves provider ordering and discards responses from superseded requests. Provider lookup, deadlines and limits are enforced in Go for native providers. The Workbench cancels their generated Wails calls when queries change, a provider is removed or the dialog closes. Native catalog changes use typed window-scoped invalidation events. Frontend-only handlers, icons and provider code stay in Svelte. [Action and Search contracts](MODULES.md#action)

## Optional desktop AI assistant

AI01 adds a trusted Secondary Sidebar view with a native model transport. The model receives no execution authority: tool proposals are validated and confirmed in the Workbench, then dispatched through the existing Search and Action registries. Plugin backend actions explicitly opt into the reserved agent owner. The provider configuration is process-owned. Knowledge assembles approved AI resource context under backend limits using live revision-bound provider reads. The exact delivery receipt stays local to the Workbench. See [AI assistant](stages/desktop/agent.md).

## Contribution registration

The trusted Workbench uses the Contribution Registry to register activities, views, editors, menus, Header actions, panel tabs, status items, actions and search providers. It forwards registrations to their authoritative registries and tracks their disposers by owner. Metadata and trusted runtime values are supplied separately. The shell consumes live catalogs for navigation, panels, controls and status. Editor cleanup uses the same protected close flow as tab closing. [Workbench contract](WORKBENCH.md#contribution-registry)

## Local plugin runtime

Linux plugins install from local directories. The host validates their manifests and negotiates the API version over a bounded JSON-RPC subprocess connection. Their external frames use opaque origins and a validated MessagePort. Android registers trusted bundles at build time and uses their compiled Go handlers and Svelte components. Both modes use the same Go service permissions, session ownership, module scopes and Workbench contribution lifecycle. EditorManager guards closing plugin resources. [Plugin boundary](PLUGINS.md)


## Plugin dependencies and composition

The Plugins module owns activation, capability resolution and session-bound
routing. Manifests declare exact capability contracts and their operations.
Providers own domain models and behavior. Mail, Contacts and Drive use the same
host calls as any other package declaring those capabilities. The SDK and
Workbench depend only on the generic contracts. [Plugin SDK and migrations](PLUGINS.md)

Contacts owns its SQLite directory, editor forms, duplicate detection and merge rules. The shared resource reference capability lets consumers discover, find and open people and organizations with a minimal projection. A separate capability provides email recipients to Mail. [Contacts capability contracts](PLUGINS.md#contacts-capabilities)

`mobile/bundled/` composes trusted Go backends for the APK.
`frontend/src/composition/android-plugins.ts` composes the plugin-owned Svelte
loaders. The Android branch in the frontend bootstrap loads that catalog.
The Mobile Workbench receives the catalog and registers contributions by owner.
Go integration fixtures under `services/plugins/` may import concrete plugins
to exercise real manifests and handlers. Production Core, services, Workbench
and SDK code use generic imports and IDs.

## Current frontend mechanisms and planned transitions

| Current mechanism | Planned transition |
| --- | --- |
| Versioned shell layout and editor workspace snapshots in the WebKit profile, plus Go-owned durable settings | Move restorable workspace metadata to host persistence as its contract matures. |
| Owner-scoped Contribution Registry and protected editor cleanup | The local plugin host binds owners to activations. Public distribution will require a stronger isolation and trust policy. |


## Experimental Android host

Mutually exclusive build constraints select `host_desktop.go` and
`host_android.go`. Android uses Wails Mobile's private files directory for the
configuration, data and cache paths. Wails installs its JNI bridge before
the Go entry point and starts the graph before serving the embedded
Workbench. The Android process owns one module graph with the six shared system
modules, the bundled Plugins host and the diagnostics service. Activity
recreation reconnects to the running graph. Desktop supplies the native
window protocol and Linux subprocess execution. [Android lifecycle](stages/mobile/native-integration.md)

## Shared Workbench Runtime

`pkgs/workbench/src/runtime/shared/runtime.ts` creates an independent registry graph and editor
manager for each shell. Search sessions and contribution registrations follow
the runtime lifetime. Shared search and navigation resolve resources through
the Editor Registry and dispatch owner-validated actions. The shells supply
workspace persistence, focus behavior, layout and native connections. Android
tracks routes to contributed screens and editor instance IDs. EditorManager
owns resource sessions and their guarded close flow. [Mobile navigation](stages/mobile/mobile-workbench.md)
[Runtime acceptance](stages/mobile/shared-workbench.md)

## Frontend platform adapters

The bootstrap uses Wails metadata and the Android bridge to select the shell
and instantiate its adapter. The platform contract exposes supported lifecycle,
window, navigation and native service capabilities together with theme and
preference storage. Both adapters expose typed Settings, Logger, Notify,
Task, Action and Search bindings. Android uses Wails' JavaScriptInterface
transport and exposes diagnostics and typed capabilities for supported native
operations. Native catalogs synchronize into the same contribution, action
and search registries on both platforms. Android suspends presentation
subscriptions when hidden and reconciles revisions after resuming.

Terminal teardown aborts the Workbench lifetime and disposes native
subscriptions and the adapter. Normal plugin deactivation still closes
owned editors through the guarded flow. Native Desktop close uses the editor
manager's shutdown decision and flushes the workspace before approving the
host's request. [Capabilities and verification](stages/mobile/platform-abstraction.md)

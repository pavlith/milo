# Milo architecture

## Implemented through Stage 10.1

- `main.go` starts the native application. `desktop/` composes the window and the `Host` Wails service. Wails runs startup and shutdown hooks, serves embedded production assets, and uses the loopback Vite dev server during development.
- The mounted Workbench invokes the generated `WorkbenchReady` binding. The binding acknowledges Workbench readiness so the host can deliver any pending close request. Generated TypeScript lives in `frontend/bindings/`. The host uses Go `slog` for lifecycle messages.
- `core/` resolves Linux application paths under the XDG config, data and cache roots with the `milo-platform` suffix. It resolves paths without creating directories. GTK uses `io.github.pavlith.milo.platform` for desktop integration, and WebKit uses that identifier for its Linux data and cache profile.
- `frontend/` contains the shared Svelte Workbench. The root pnpm workspace includes the Workbench, TypeScript SDK, Mail and Hello World; the root lockfile pins their dependencies. It renders seven regions and one or two editor groups. The unified Header hosts the application menu, Command Center and layout and window controls. Nested PaneForge groups store layout in the WebKit profile. Workbench storage version 3 retains validated editor group and tab metadata. [App Shell](WORKBENCH.md#app-shell)
- On Linux the host configures Wails frameless mode and exposes its choice through Wails flags. The Header uses platform window controls and observes native maximize/restore events. System decorations are available as a launch option. [Unified Header](WORKBENCH.md#unified-header)
- The local typed Menu Registry owns application menu composition. Items reference the same actions as the palette, keyboard shortcuts and Workbench controls. [Menu Registry](WORKBENCH.md#menu-registry)
- The typed Editor Registry resolves owner-scoped editor types and lazily imports Svelte renderers. The Editor Manager owns tab instances, independent group state, transient maximization, MRU navigation and editor sessions. It collapses groups emptied by close or move and supports merging without disposal. Svelte mounts the active renderer in each group and creates its session when the renderer is rendered. A single Workbench dialog handles dirty close decisions and lifecycle failures. [Editor contracts](WORKBENCH.md#tab-and-editor-model)
- Wails intercepts native close and application quit. The host sends a scoped close request to the live Workbench and resumes close after the editor manager approves it. The editor layout stays available for workspace restoration. [Dirty-state lifecycle](WORKBENCH.md#dirty-state-and-close)

## Shared frontend packages

`pkgs/theme` owns the Carbon-inspired color tokens and Tailwind mappings used by the host. `pkgs/ui` owns portable Svelte UI primitives and shared settings styles. The TypeScript SDK keeps its existing UI paths as compatibility entrypoints. All host shadcn groups live in `pkgs/ui/shadcn`; localized labels are injected by the host. `pkgs/workbench` owns the shared runtime, contributions, editor management, actions, menu and search registries. Desktop layout, header, editor area, command palette, menu, panel, status bar, shared mobile UI and navigation are also packaged; host shell composition, service-specific mobile screens and native adapters remain in `frontend/`. Host source imports the package exports directly; Vite and TypeScript use only the general host alias. `pkgs/view` contains dependency-free TypeScript pagination, selection and date formatting, plus shared sorting, filtering, grouping, Svelte lists, disclosure trees, native DataTable and typed ObjectPresenter consumed by Mail, Settings, Logger, Tasks and mobile Notifications. Owned object editors delegate to the existing EditorManager after host authorization. Packages must not import host bindings or plugin code. See [package architecture](PACKAGES.md).

## Platform boundaries

The frontend composition root selects the density for each platform. Trusted Android extensions inherit it from the document. Isolated Linux frames receive resolved appearance through the existing SDK channel and apply the shared token allowlist inside their own document. [Design system](DESIGN_SYSTEM.md)

| Layer | Responsibility |
| --- | --- |
| Core | Bootstrap, platform paths, service lifecycle, registration infrastructure, IPC and extension supervision |
| Modules | Trusted system services and their Workbench contributions |
| Extensions | Domain logic, storage and UI distributed as Linux packages or Android APK bundles |
| Workbench | Svelte rendering, layout, tabs, reactive UI state, keyboard interaction, themes and translations |
| SDK | Versioned public schemas, protocol and clients for capability-scoped extension access |

Go owns system services, background operations, persistent application data and extension supervision. Use standard Go facilities and official Wails services where they fit. Wails 3 owns native desktop integration, lifecycle hooks, service registration, generated bindings and frontend event delivery. Reuse Wails facilities before adding infrastructure, and use one authoritative implementation for each system module.

The trusted Workbench calls a small typed Wails bridge and receives scoped events. A module may expose Go operations through that bridge and contribute a Svelte view. Untrusted extension UI must never receive privileged Wails bindings. The extension host mediates SDK calls and UI messages using session identity and capabilities. SDK clients depend on public contracts without importing host internals or generated Wails bindings. [Extension boundary](EXTENSIONS.md)

Built-in service code lives in `services/`. Notifications live in `services/notification/` and the plugin host in `services/plugins/`. Public extension contracts and clients live in `sdk/`. The standalone Go SDK has its own module and checkout-local consumers use a module replacement. First-party plugins live in `plugins/` and independently buildable examples live in `examples/`. Both produce isolated extension packages through `build/plugins/`. The Android host registers their bundled Go backends through `mobile/bundled/` and the Workbench registers their trusted mobile surfaces.

## Built-in module lifecycle

Each native host creates one `core/lifecycle.Manager` through `services/system`.
The first Wails service starts the graph with the application context and
shuts it down with a fresh five-second deadline. The manager validates the
graph, starts modules in dependency order and rolls back partial startup
with owner-scoped resource disposal. Desktop adds Extensions before
startup. Approved Desktop close routes through the Workbench's dirty-editor
decision before Wails calls the host shutdown hook.
[Module lifecycle](MODULES.md#common-lifecycle)

## System module data and events

The shared graph registers Settings, Logger, Notify, Task, Action and Search.
Logger depends on Settings and Action. Task depends on Logger, Notify and
Search. Each module exposes its Go Workbench facade through generated Wails
bindings. Task execution, notification publication and log production stay
inside Go. [Module APIs](MODULES.md#implemented-services)

Settings uses versioned JSON in each host's configuration location. Logger,
Notify and Task retain bounded histories in memory. Each mounted Workbench
shares one projection per data service. Projections subscribe before
requesting a snapshot, apply consecutive revisions and recover gaps through a
snapshot with bounded retry backoff. Both hosts send module events through the
Workbench window's bounded Wails queue. Tasks supplement events with
adaptive snapshot reconciliation. Output releases its subscription when
hidden. [Background policy](PERFORMANCE.md#background-policy)

## Action and Search boundary

A Workbench action is either a local handler or a projection of registered Go metadata. Local layout, tab and dialog changes run in Svelte through the same dispatcher used by menu items and keyboard shortcuts. Go handlers run via generated Wails methods with cancellable contexts. Each side validates data and checks the context and ownership rules available at its boundary. Go receives action IDs, arguments and Workbench context flags. Trusted host services independently enforce their own state and data constraints.

Search providers run independently. The Workbench merges results as each local provider or Go call completes. It preserves provider ordering and discards responses from superseded requests. Provider lookup, deadlines and limits are enforced in Go for native providers. The Workbench cancels their generated Wails calls when queries change, a provider is removed or the dialog closes. Native catalog changes use typed window-scoped invalidation events. Frontend-only handlers, icons and provider code stay in Svelte. [Action and Search contracts](MODULES.md#action)

## Contribution registration

The trusted Workbench uses the Contribution Registry to register activities, views, editors, menus, Header actions, panel tabs, status items, actions and search providers. It forwards registrations to their authoritative registries and tracks their disposers by owner. Metadata and trusted runtime values are supplied separately. The shell consumes live catalogs for navigation, panels, controls and status. Editor cleanup uses the same protected close flow as tab closing. [Workbench contract](WORKBENCH.md#contribution-registry)

## Local extension runtime

Linux extensions install from local directories. The host validates their manifests and negotiates the API version over a bounded JSON-RPC subprocess connection. Their external frames use opaque origins and a validated MessagePort. Android registers trusted bundles at build time and uses their compiled Go handlers and Svelte components. Both modes use the same Go service permissions, session ownership, module scopes and Workbench contribution lifecycle. EditorManager guards closing extension resources. [Extension boundary](EXTENSIONS.md)


## Contacts and Mail

Contacts is an independent plugin with private SQLite storage. It projects domain records into the shared view components and opens resources through the existing Workbench registries. The Linux subprocess and Android bundle share the Go handler. The host brokers optional Mail and Contacts integration through an action and a narrow recipient projection. The two plugins have independent activation, storage and UI code. [Integration contract](EXTENSIONS.md#mail-and-contacts)

## Current frontend mechanisms and planned transitions

| Current mechanism | Planned transition |
| --- | --- |
| PaneForge layout keys, version 3 `milo.workbench` storage and Go-owned durable settings | Move restorable workspace metadata to host persistence as its contract matures. |
| Owner-scoped Contribution Registry and protected editor cleanup | The local extension host binds owners to activations. Public distribution will require a stronger isolation and trust policy. |


## Experimental Android host

Mutually exclusive build constraints select `host_desktop.go` and
`host_android.go`. Android uses Wails Mobile's private files directory for the
configuration, data and cache paths. Wails installs its JNI bridge before
the Go entry point and starts the graph before serving the embedded
Workbench. The Android process owns one module graph with the six shared system
modules, the bundled Extensions host and the diagnostics service. Activity
recreation reconnects to the running graph. Desktop supplies the native
window protocol and Linux subprocess execution. [Android lifecycle](stages/mobile/native-integration.md)

## Shared Workbench Runtime

`workbench/shared/runtime.ts` creates an independent registry graph and editor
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
subscriptions and the adapter. Normal extension deactivation still closes
owned editors through the guarded flow. Native Desktop close uses the editor
manager's shutdown decision and flushes the workspace before approving the
host's request. [Capabilities and verification](stages/mobile/platform-abstraction.md)

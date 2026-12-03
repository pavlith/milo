# Milo architecture

## Implemented through Stage 10.1

- `main.go` starts the native application. `app/` composes the window and the `Host` Wails service. Wails runs startup and shutdown hooks, serves embedded production assets, and uses the loopback Vite dev server during development.
- The mounted Workbench invokes the generated `WorkbenchReady` binding. The binding acknowledges Workbench readiness so the host can deliver any pending close request. Generated TypeScript lives in `frontend/bindings/`. The host uses Go `slog` for lifecycle messages.
- `core/` resolves Linux application paths under the XDG config, data and cache roots with the `milo-platform` suffix. It resolves paths without creating directories. GTK uses `io.github.pavlith.milo.platform` for desktop integration, and WebKit uses that identifier for its Linux data and cache profile.
- `frontend/` contains the Svelte Workbench and the pnpm workspace. It renders seven regions and one or two editor groups. The unified Header hosts the application menu, Command Center and layout and window controls. Nested PaneForge groups store layout in the WebKit profile. Workbench storage version 3 retains validated editor group and tab metadata. [App Shell](WORKBENCH.md#app-shell)
- On Linux the host configures Wails frameless mode and exposes its choice through Wails flags. The Header calls window operations through the official runtime and observes native maximize/restore events. System decorations are available as a launch option. [Unified Header](WORKBENCH.md#unified-header)
- The local typed Menu Registry owns application menu composition. Items reference the same actions as the palette, keyboard shortcuts and Workbench controls. [Menu Registry](WORKBENCH.md#menu-registry)
- The typed Editor Registry resolves owner-scoped editor types and lazily imports Svelte renderers. The Editor Manager owns tab instances, independent group state, transient maximization, MRU navigation and editor sessions. It collapses groups emptied by close or move and supports merging without disposal. Svelte mounts the active renderer in each group and creates its session when the renderer is rendered. A single Workbench dialog handles dirty close decisions and lifecycle failures. [Editor contracts](WORKBENCH.md#tab-and-editor-model)
- Wails intercepts native close and application quit. The host sends a scoped close request to the live Workbench and resumes close after the editor manager approves it. The editor layout stays available for workspace restoration. [Dirty-state lifecycle](WORKBENCH.md#dirty-state-and-close)

## Platform boundaries

| Layer | Responsibility |
| --- | --- |
| Core | Bootstrap, platform paths, service lifecycle, registration infrastructure, IPC and extension supervision |
| Modules | Trusted system services and their Workbench contributions |
| Extensions | Independently installed domain logic, domain storage and UI |
| Workbench | Svelte rendering, layout, tabs, reactive UI state, keyboard interaction, themes and translations |
| SDK | Versioned public schemas, protocol and clients for capability-scoped extension access |

Go owns system services, background operations, persistent application data and extension supervision. Use standard Go facilities and official Wails services where they fit. Wails 3 owns native desktop integration, lifecycle hooks, service registration, generated bindings and frontend event delivery. Reuse Wails facilities before adding infrastructure, and use one authoritative implementation for each system module.

The trusted Workbench calls a small typed Wails bridge and receives scoped events. A module may expose Go operations through that bridge and contribute a Svelte view. Untrusted extension UI must never receive privileged Wails bindings. The extension host mediates SDK calls and UI messages using session identity and capabilities. SDK clients depend on public contracts without importing host internals or generated Wails bindings. [Extension boundary](EXTENSIONS.md)

Built-in service code lives in `modules/`. Public extension contracts and clients live in `sdk/`. The standalone Go SDK has its own Go module; the host and examples can use a checkout-local replacement. Independently buildable examples live in `extensions/examples/`.

## Built-in module lifecycle

`app.Run` creates one `core/module.Manager` per desktop host. The pinned Wails 3 nightly orders services by registration and supplies an application-lifetime context. Milo uses the existing Host service as the single entry point for module startup and shutdown. The manager adds graph validation, deterministic dependency traversal, partial-start rollback and per-module resource disposal. Its inventory is a Go API within the trusted host. Workbench readiness continues to use the existing generated call and window-scoped event. [Module contract](MODULES.md#common-lifecycle)

The native close and quit gates still wait for the Workbench's dirty-editor decision. Approved shutdown reaches `Host.ServiceShutdown` with a fresh deadline because Wails cancels the application context before shutdown hooks run. Cancelled close leaves the modules running.

## System module data and events

The composition root registers Settings, Logger, Notify, Task, Action, Search and Extensions in one Module Manager. Logger depends on Settings and Action. Task depends on Logger, Notify and Search. Action and Search own their registries and have independent lifecycles. Only the Host has Wails lifecycle hooks. Each module provides a small Workbench facade for generated bindings, while producer methods such as task execution, notification publication and logging stay in Go. [Module APIs](MODULES.md#implemented-services)

Settings stores versioned JSON under the XDG config root. Logger, Notify and Task keep bounded in-memory histories. The Workbench maintains one projection per service. It listens for revisioned deltas before requesting the snapshot, discards covered updates, and refreshes the snapshot when it detects a revision gap. The host dispatches module events through the Workbench window's bounded Wails queue. Projection recovery retries stalled revisions with bounded backoff and avoids publishing unchanged snapshots. The Tasks projection supplements revisioned events with adaptive periodic snapshot reconciliation. [Background policy](PERFORMANCE.md#background-policy) Svelte components share projections and release subscriptions when the last view unmounts. PaneForge and the editor workspace persist to the WebKit profile. Settings opens in a modal backed by the same Go projection. [Workspace storage](WORKBENCH.md#workspace-storage)

## Action and Search boundary

A Workbench action is either a local handler or a projection of registered Go metadata. Local layout, tab and dialog changes run in Svelte through the same dispatcher used by menu items and keyboard shortcuts. Go handlers run via generated Wails methods with cancellable contexts. Each side validates data and checks the context and ownership rules available at its boundary. Go receives action IDs, arguments and Workbench context flags. Trusted host services independently enforce their own state and data constraints.

Search providers run independently. The Workbench merges results as each local provider or Go call completes. It preserves provider ordering and discards responses from superseded requests. Provider lookup, deadlines and limits are enforced in Go for native providers. The Workbench cancels their generated Wails calls when queries change, a provider is removed or the dialog closes. Native catalog changes use typed window-scoped invalidation events. Frontend-only handlers, icons and provider code stay in Svelte. [Action and Search contracts](MODULES.md#action)

## Contribution registration

The trusted Workbench uses the Contribution Registry to register activities, views, editors, menus, Header actions, panel tabs, status items, actions and search providers. It forwards registrations to their authoritative registries and tracks their disposers by owner. Metadata and trusted runtime values are supplied separately. The shell consumes live catalogs for navigation, panels, controls and status. Editor cleanup uses the same protected close flow as tab closing. [Workbench contract](WORKBENCH.md#contribution-registry)

## Local extension runtime

Extensions are installed from local directories and require explicit activation. The Go host validates the manifest and negotiates the API version over a bounded JSON-RPC subprocess connection. It derives ownership from each activation, uses the existing Go service APIs and releases them through a standalone module scope. The Workbench connects declared UI surfaces to the Contribution Registry and closes owned editors before deactivation. External frames have opaque origins and communicate through a validated MessagePort. Public distribution and OS sandboxing are later work. [Extension boundary](EXTENSIONS.md)

## Current frontend mechanisms and planned transitions

| Current mechanism | Planned transition |
| --- | --- |
| PaneForge layout keys, version 3 `milo.workbench` storage and Go-owned durable settings | Move restorable workspace metadata to host persistence as its contract matures. |
| Owner-scoped Contribution Registry and protected editor cleanup | The local extension host binds owners to activations. Public distribution will require a stronger isolation and trust policy. |


## Experimental Android host (M01)

The root entrypoint delegates through mutually exclusive Go build constraints:
`host_desktop.go` retains the existing `app.Run`, while
`host_android.go` composes a minimal Wails application. Android embeds the
same Vite frontend and registers only the bounded `mobile.Service` diagnostic
binding. It obtains private files storage from Wails' native Mobile manager.
The frontend uses Wails platform detection and lazily mounts a mobile diagnostic
screen instead of the desktop Workbench. M01 intentionally does not start
desktop modules, editor sessions, native window controls or extension
subprocesses on Android. No mobile extension compatibility is implied.

The mobile diagnostic uses Wails' supported by-name binding API so the temporary
Android service does not require desktop-generated binding stubs. The future
shared runtime and platform adapters belong to M02–M03. See [Mobile
Foundation](MOBILE.md). ARM64 APK CI and owner-reported phone smoke passed on
2026-12-03.


## Shared Workbench Runtime (M02.1)

`frontend/src/lib/workbench/shared/runtime.ts` creates one ActionRegistry,
SearchRegistry, ContributionRegistry and bound EditorManager per shell.
Context resolution, action failure reporting, editor registration before
workspace restore, and editor feedback are injected by the shell. There are
no native connections, storage reads or desktop components in this factory.

Desktop `app.svelte` uses that graph with its existing Welcome editor,
workspace persistence, focus context and close dialog. Desktop-specific
window operations, shortcuts, system contributions and extension connections
remain owned by the desktop shell. Android diagnostics use the same factory
and owner-scoped action registration for the existing M01 probe, event and
theme controls; no desktop Go service is connected. The shared runtime
does not yet define the final mobile navigation or extension adapter.


### Runtime lifetime (M02.2)

Each mounted shell owns an abortable, terminal lifetime. Disposers start in
reverse registration order, cleanup is idempotent, and shell subscriptions,
native connections and persistence are stopped before editor sessions and
contribution registrations are released. Final unmount is distinct from
normal owner deactivation and the native guarded close handshake. It does
not authorize discarding user edits while a shell is mounted. Owner
deactivation still goes through protected editor close. No Android
background/resume lifecycle is introduced by this stage.


### Shared search and navigation (M02.3)

The shared Workbench search layer provides command ranking and built-in action
and editor providers. Desktop's command center retains its history, keyboard
handling and dialog behavior; Settings search remains a desktop module
contribution. The shared editor navigation registers the existing open-editor
and focus-tab actions with injected shell focus behavior. Runtime-bound search
sessions cancel on terminal unmount. Android diagnostics use the same search
providers and navigation to open a registered read-only runtime details editor;
the mobile renderer and explicit Back control are shell-owned. No native back
gesture, persistent mobile navigation stack or desktop module service is added.

# Plugin SDK and host

Milo supports explicitly trusted local developer packages on Linux amd64 and arm64. Open **Plugins** in the Activity Bar, use **Choose Folder** or enter the absolute path to a built package directory, and choose **Install**. Search installed packages by name, ID or version, and filter by lifecycle status. Review the API version, entrypoints, declared permissions and any diagnostics before choosing **Activate**. Installation does not start code, and Milo starts with installed packages disabled on each launch. Native backends run as the current OS user and can access files and the network outside the SDK. Actual OS isolation and public distribution belong to Stage 12.

**Deactivate** first closes the plugin's tabs through the Workbench's protected editor close flow. It then removes the activation's contributions, cancels registered operations and stops its subprocess. Failed activation rolls back partial registrations. Use **Retry Activation** to retry a failed package after resolving its diagnostic. Lifecycle operations are serialized per package. An unexpected exit marks the package failed and removes its available contributions. The row menu offers **Uninstall** for an inactive package and asks for confirmation before removing its files. Plugin-owned data stays in `$XDG_DATA_HOME/milo-platform/plugins/data/<id>`, with the usual XDG default of `~/.local/share`. Installed versions live under `plugins/packages/<id>/<version>` within the Milo data root. Reinstalling requires uninstalling the previous package first.

On Android, open **Settings → Plugins** for APK-bundled plugins. The screen shows name, version, description, compatible platforms, capabilities, status and activation diagnostics. Activate or deactivate each bundle explicitly. To change the installed bundles, install a different APK. [Android runtime and registration](stages/mobile/plugin-runtime.md)

## Standard collection UI

Import `CollectionView` from `@milo-platform/plugin-ui/view` when building a Svelte plugin in the Milo workspace. Pass the plugin’s paged state, localized feedback, a retry snippet and a keyed renderer. An optional toolbar snippet groups workspace actions and filters; `next` supplies the label and page callback. Mail, Contacts, Drive, My Tasks, Pages and Calendar use this composition with their own queries, selection rules and renderers. Pages supplies its existing cursor navigation as a pagination snippet. Calendar uses append pagination with a cursor tied to its selected week and calendar.

Declare host sidebar placement through the validated v1 manifest. Set `movable: true` on a primary view to let users move it to Secondary and return it to its owning activity. My Tasks opts in. A package that uses this field requires a Core that recognizes it. The SDK component runs inside the existing isolated surface and has no access to the host contribution registry or action authorization. [Workbench view containers](WORKBENCH.md#view-containers)

A desktop secondary view with the ID `<plugin-id>.inspector` follows that plugin's focused editor. Its `onResources` subscription receives the focused resource or the selection published by that editor via `setViewSelection`. Compose the view with `EntityDetails` and supply the plugin's loader and property snippets.

### Configurable table columns

Use `@milo-platform/view/table` for both the table and its column manager. Pass the plugin translator, row renderer and bridge from the surrounding surface. Place the manager in a toolbar or the table’s `actions.header` snippet. Include the shared Popover and Tooltip sources in the plugin’s Tailwind scan.

```svelte
<script lang="ts">
    import { ColumnManager, createTableColumns, DataTable } from "@milo-platform/view/table";

    // Inside a component with bridge, t, items and cell supplied by the plugin.
    const columns = createTableColumns("directory.people", () => [
        { id: "name", title: t("name"), hideable: false },
        { id: "email", title: t("email") },
        { id: "phone", title: t("phone"), defaultVisible: false },
    ], bridge.columnStorage);
</script>

<ColumnManager {columns} title={t("columns")} resetLabel={t("resetColumns")}
    moveLabel={(title) => t("moveColumn", title)} hint={t("moveColumnHint")} />
<DataTable {items} columns={columns.visible} keyOf={(item) => item.id} {cell} />
```

Choose a unique, stable table ID per directory. Translate only titles and controls. Keep column IDs unique and list former IDs in `previousIds` when an ID changes. New movable fields follow the saved order, removed fields are ignored and `reorderable: false` reserves a field’s schema position. At least one data column stays visible. Selection and action cells stay outside the managed columns. The caller retains sorting, row keys and selection. Users can drag a handle or focus it and press ↑ or ↓.

Desktop supplies a per-plugin snapshot through `bridge.columnStorage` on connection. The host saves committed changes in the local profile, with a 128-character table ID limit and 65,536 characters of JSON per plugin. Reset removes only that table’s entry. The versioned payload contains column IDs in order and the hidden subset. Keep row values and translations out of IDs. Already open frames keep their own layout until reconnected. Older hosts and unavailable storage allow session-only changes. Other consumers can pass a synchronous `ColumnStorage` adapter or omit it for in-memory use.

## API version 1 package

A package is an unpacked directory with a UTF-8 `manifest.json` and one or both entrypoints. The host stages a copy on the same filesystem and atomically installs it. It rejects symlinks, special files, traversal, unsupported platforms, invalid API or version values, conflicting IDs, unknown permissions and invalid contribution targets. Package files are limited to 64 MiB total and 512 entries. The manifest is limited to 64 KiB and the frontend HTML to 2 MiB. The frontend limit covers the complete isolated HTML (bundled JavaScript and CSS), not document content, uploaded files or RPC payloads; those retain their independent limits.

Desktop can link a trusted backend into the host and distribute the isolated
frontend separately. The manifest declares `entrypoints.host` instead of an
executable path. Desktop checks the exact package ID and entrypoint against
its compiled registrations. An installed package cannot supply Go code or
SQL through this mechanism. Pages uses `pages.v1` and its own frontend
package. Reinstall the updated Pages package when upgrading from the earlier
executable package. Uninstalling the package preserves the profile data.


```json
{
  "id": "example.hello",
  "name": "Hello World",
  "version": "0.1.0",
  "apiVersion": "1",
  "entrypoints": {
    "backend": { "linux-amd64": "backend/linux-amd64/hello-world" },
    "frontend": "frontend/index.html"
  },
  "permissions": ["action.register", "action.invoke", "search.register", "logger.write", "notify.publish"],
  "contributes": {
    "activities": [{ "id": "example.hello.activity", "title": "Hello World", "icon": "box" }],
    "views": [{
      "id": "example.hello.sidebar",
      "title": "Hello World Sidebar",
      "region": "primary",
      "activity": "example.hello.activity"
    }],
    "editors": [{ "id": "example.hello.editor", "title": "Hello World" }],
    "actions": [{
      "id": "example.hello.open",
      "title": "Open Hello World",
      "editor": "example.hello.editor"
    }]
  }
}
```

A backend action can optionally declare `agentTool`, a nonempty argument-contract description of at most 512 UTF-8 bytes. The host delegates that action to the reserved `milo.agent` owner. The assistant presents every invocation and its arguments for user approval; plugin-side validation remains mandatory. Editor and dialog contributions cannot opt in through this field. Do not expose broad or destructive operations; prefer narrow insert-only or previewable actions. [Desktop AI assistant](stages/desktop/agent.md)

All contribution IDs are unique within the manifest and start with the plugin ID and a dot. Metadata can include `order` and a host icon name (`box`, `file`, `search`, `terminal`). Activities can own Primary Sidebar views. Secondary Sidebar views omit `activity`. Panels, footer status items and editors use the same HTML entrypoint. The UI SDK identifies the rendered surface by kind and ID. API v1 editor frames hold transient UI state. Resource editors can report dirty state and keep bounded presentation state for the lifetime of the tab. Plugins own their save operations.

### Opening resource editors

Editors are singletons by default. To open individual resources, declare an editor with `"resource": true` and an owned action with `"editor"` set to that editor ID and `"acceptsArguments": true`. Invoke the action with `bridge.invoke({ id, args: { resource } })` and the `action.invoke` grant. The action requires exactly one nonempty opaque string, up to 512 UTF-8 bytes. The renderer receives it as `surface.resource` on Linux and `tab.resource` in the trusted Android component. The Workbench uses the editor type and resource to focus an existing tab in the current group or open a new one. The plugin interprets the reference and checks it against its own data. Keep credentials and message bodies out of resource references.

### Opening modal editors

Declare `dialogs` entries with `id`, `title`, optional localization metadata, `resource` and `compact`. An action's `dialog` points to a dialog owned by the same plugin. `acceptsArguments` matches `resource`. A resource dialog accepts one `resource` argument, like a resource editor. Your existing `action.register` and `action.invoke` grants cover registration and bridge invocation. A resource editor action can declare its owned `activity` to reveal its sidebar on navigation.

When the action runs, Workbench opens the declared dialog above the layout and mounts a new isolated UI surface with `bridge.surface.kind === "dialog"`. Use the surface ID and optional resource to load the form. Report change and save state with `bridge.setDialogStatus(dirty, saving)`. Use `bridge.requestDialogClose()` for Cancel and `bridge.completeDialog()` after the durable operation succeeds. Workbench handles Escape, dirty confirmation, focus restoration, quit and owner deactivation. The status and close messages address the authenticated dialog instance.

Use `bridge.dataChanged()` after durable changes so same-activation surfaces subscribed via `bridge.onDataChanged()` and the owner's active search can refresh. Use `bridge.updateResourceTitles(editor, resource, title, icon?)` to rename matching open tabs of an owned resource. Use `bridge.closeResource(editor, resource, fallback?)` after removing a resource to retire its tabs and recent-close entries. The optional fallback belongs to the same resource editor and opens if the removed resource was focused. Workbench applies the existing dirty-editor protection.

`bridge.resourceStatus(editor, resource)` reports `{open,dirty}` across all owned
tabs, including inactive groups. It rejects editor IDs belonging to another
activation; it returns no document content. Sidebar mutations use it before
renaming, duplicating or retiring a page so a saved snapshot cannot overwrite
an open draft. The content revision remains authoritative for the write.
`bridge.openResourceGraph(address)` opens the existing trusted local Graph
action for a canonical resource owned by this activation. It does not expose
Graph data to the plugin or grant access to other owners. Both methods are
UI-only Workbench handoffs on the authenticated frame port.


### Sidebar navigation contributions

A primary view entry can include `navigation` with an `action` ID and an optional `resource` string. Milo renders the entry as a standard navigation item and selects it when the focused editor tab matches the action’s editor and resource. Reference an editor action declared by the same plugin. Resource editor actions require a nonempty resource of at most 512 UTF-8 bytes. Singleton editor actions omit `resource`. Navigation items belong to their activity and use the manifest order.

Drive declares two navigation entries for its root and trash. Both reference the same owned editor action, with `root` and `trash` as their respective resources. The Workbench dispatches the action with the plugin owner and checks the requested editor through the existing runtime path. The resulting editor still runs in the isolated plugin surface. Packages with `navigation` require a Core that supports the field.

Declare `sidebarActions` to place existing actions next to an owned activity or view. Each entry supplies its own ID, `target`, `action` and `placement` (`header`, `create`, `inline` or `overflow`). Optional `args` use the action's existing reference contract. Use `order` for menu ordering and `title`, `titleKey` and `icon` to override the action presentation. `visibility: "hover-focus"` applies to header and inline items. Use `destructive` for destructive controls. Inline entries target navigation views. Inside a custom isolated surface, compose NavigationItem with typed row actions that use the same UI controls and invoke the plugin's owned actions.

On desktop, a Create action can end its `args.resource` with `{newId}`. Workbench substitutes a fresh 32-character hexadecimal ID on each invocation, preserving any plugin-defined prefix.

### Menu contributions

Menus can contribute sections, groups, submenus, items and separators. A child can attach to `milo.workbench.file`, `milo.workbench.edit`, `milo.workbench.view`, `milo.workbench.help` or an eligible earlier item in its own manifest. Menu items and header actions reference an action declared by the same plugin. The Workbench may place header actions in its overflow menu to fit the window. An action can open an owned editor with an `editor` reference or be handled in Go. Set `acceptsArguments` for resource editor actions and backend actions that take string arguments. Search providers require a backend. Search results and notification buttons can reference the plugin's own actions. [Contribution Registry](WORKBENCH.md#contribution-registry)

## Go SDK and subprocess protocol

Build the backend as a separate executable using [the Go SDK](../sdk/go/). When building against this checkout, use `github.com/pavlith/milo/sdk/go` with a local Go module replacement pointing to `sdk/go`. The Go SDK uses the standard library. In this repository the root pnpm workspace supplies the TypeScript SDK via `workspace:*`; use the single root lockfile and `task deps` for pinned dependencies. See the [standalone Contacts package](stages/plugins/contact.md) for a buildable consumer.

The Go SDK package `local` binds a private store to owned action, query and search handlers on both transports. Plugins supply their SQLite driver. Call `OpenSQLite(ctx, dir, file, schema, migrations...)` with the release schema at version 1 and an ordered list of subsequent migrations. The helper enables foreign keys and WAL, initializes an empty database or advances a supported version in a transaction, and rejects incompatible versions without deleting data. Mail retains its separate credential and SMTP recovery lifecycle. [SQLite baselines](stages/desktop/lc13.md#sqlite-baselines)

The process communicates via UTF-8 JSON-RPC 2.0 over stdin and stdout, with one JSON object per line, positive integer request IDs and a 256 KiB frame limit. Reserve stdout for protocol messages. Stderr is diagnostic output and the host does not ingest it as authorized Logger messages. The host sends `extension/initialize` with its API version, assigned session, package ID, granted permissions and data directory. The backend echoes the API version and session. After registering the native catalogs, the host sends `extension/activate`. Desktop and Android Workbench surfaces are published only after the backend commit succeeds; if UI registration then fails, the host rejects and tears down the activation. The host dispatches `action/invoke`, `search/query` and `task/run` to SDK handlers. `$/cancelRequest` forwards cancellation to a handler context. Handshake, invocation, query and graceful shutdown have deadlines. On shutdown the host sends `extension/shutdown` and terminates the Linux process group if it remains running.

| Grant | API v1 capability |
| --- | --- |
| `action.register` | Declare actions in the manifest and bind backend handlers or owned editor references. |
| `action.invoke` | Invoke the session's own declared actions. Direct Go calls target backend actions. UI calls can also open a declared editor through the Workbench. |
| `search.register` | Declare search providers and handle bounded queries in the backend. |
| `logger.write` | Publish an owner-labelled message through Milo Logger. |
| `notify.publish` | Publish in-app notifications with optional references to owned actions. |
| `settings.theme` | Read Milo's theme preference. |
| `task.run` | Start a cancellable Go task handled by the plugin backend. API v1 reports indeterminate progress. |
| `data.query` | Read structured JSON data from an owned backend handler. UI only, with 16 KiB requests and 64 KiB results. |
| `data.store.read` | Read the plugin's Data collections and resolve its declared namespaces. |
| `data.store.write` | Mutate records and preview record batches in the plugin's collections. |
| `data.store.schema` | Register manifest schemas on activation. Together with write access, manage dynamic collections, groups, fields, indexes, views, computed values and imports. |
| `integration.provide` | Publish manifest-declared capability operations through owned backend handlers. |
| `integration.call` | Find and call only the capability versions and operations listed in the consumer manifest. |
| `file.save` | Export a bounded stream from a declared file source to a user-selected Linux destination. |

The host derives ownership from the connection or the Workbench activation and verifies grants and arguments per call. Stable errors include incompatible (`-32001`), permission denied (`-32002`), unavailable (`-32003`), invalid arguments (`-32602`), cancelled (`-32800`) and internal (`-32603`). The Go Action and Search registries remain authoritative for native registrations. The Workbench consumes their existing catalogs and uses the Contribution Registry for UI registrations.

A trusted bundled backend uses the same Go SDK handler and client. The host calls its handlers in-process and applies the same grants, scope and owner validation. The plugin's transport-independent Go package can serve both builds. Each bundled plugin owns its mobile UI declarations and lazy renderer loaders in `mobile/contribution.ts`. Wire it into `mobile/bundled/` and `frontend/src/composition/android-plugins.ts` when shipping it in the APK. [Contacts on Android](stages/plugins/contact.md)

## Isolated TypeScript UI on Linux

Bundle HTML, JavaScript and CSS into one frontend HTML document. Resources can be inlined, with data URLs for images and fonts. Milo renders the document in an iframe with `sandbox="allow-scripts allow-forms"` and an opaque origin. The document's CSP permits inline scripts and styles and blocks network fetches, external script loads, form navigation and nested frames. Form submit handlers run inside the isolated document. The iframe has no host DOM access. The pinned Wails Linux guard blocks reserved native messages from child frames.

Use [the TypeScript SDK](../sdk/typescript/) to connect once for each rendered surface. Milo accepts a transferred MessagePort only from the expected frame, with an opaque origin and the per-document nonce. It then sends the surface kind, ID and current theme and locale on that port. The bridge accepts bounded, validated requests for logging, notifications, theme preference and owned action invocation. The plugin never receives the privileged Wails bindings or backend session token. The channel closes when the surface unmounts or navigates. A successful frontend document is cached for the current activation only. Failed reads are not retained; use the surface’s Retry action to load a fresh frame without reinstalling or deleting plugin data. The Workbench console reports the contribution ID, owner, surface kind and failure phase without recording tokens or bridge payloads. External UI packages are local and trusted even with the DOM and bridge boundaries in place.

## Future plugins

Marketplace distribution, archive packaging, remote installs, automatic updates, and OS-level sandboxing are later work. Mail uses opaque resource references and owns its data and protocol logic. Contacts and Calendar also remain separate plugins.

### Owner-scoped data queries

A package with a backend may opt into `data.query`. UI calls use `bridge.query<T>(id, input, signal?)` with a JSON object and an operation ID starting with the plugin ID and a dot. The host checks the active session, permission, owner prefix and request size; only registered SDK `Handler.Data` handlers can respond. The same contract applies to Linux JSON-RPC (`data/query`) and trusted bundled calls. A query is read-only by convention (trusted backend code enforces domain semantics). Responses are limited to 64 KiB of JSON and errors are sanitized by the host. Calls have the Workbench deadline and are cancelled on session teardown. An optional abort signal cancels the caller's wait and asks supported hosts to cancel the backend request. Large messages need a paginated or chunked operation rather than a larger wire frame. The existing API version stays at 1; older hosts do not implement this optional grant.

### Plugin Data schemas

Use `dataSchemas` in the package manifest to declare collections. This
fragment creates a private collection with a unique title index.

```json
{
  "permissions": ["data.store.read", "data.store.write", "data.store.schema"],
  "dataSchemas": [{
    "namespace": "notes",
    "version": 1,
    "name": "Notes",
    "fields": [{
      "id": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
      "name": "Title",
      "kind": "text",
      "required": true
    }],
    "indexes": [{
      "id": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",
      "kind": "unique",
      "fields": ["aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"]
    }]
  }]
}
```

The host derives the owner from the active package. A namespace starts
with a lowercase letter and contains up to 63 lowercase letters, digits,
underscores or hyphens. Keep it stable. Two packages can declare `notes`
independently. Field and index IDs use 32 lowercase hexadecimal characters.

The host validates the manifest at installation and registers all its
schemas in one transaction before the backend activate callback. A failed
registration prevents activation and rolls back every declaration. A later
backend failure releases the session while committed collections remain
available for the next activation. Disabling or uninstalling a package
retains its Data collections.

Use `client.DataStore().ResolveSchema(ctx, "notes")` in Go or
`await bridge.dataStore.resolveSchema("notes", signal)` in TypeScript.
The result includes `namespace`, `version`, `collectionId` and `revision`.
Use the returned revision for record operations. The declaration version
tracks releases and the collection revision tracks optimistic concurrency.
The SDK uses existing Data read/write calls with 16 KiB requests and
64 KiB responses. A plugin needs read and schema grants for registration.
Record writes require the write grant.

Start at version 1 and increment by one for each schema change. Identical
re-registration preserves IDs and revisions. The host rejects a changed
declaration at the same version, downgrades, skipped versions and unsafe
field changes. Keep stable field IDs across renames. Existing indexes must
remain compatible with the new fields. Use manifest upgrades for declared
collections. Runtime schema operations apply to dynamically created
collections only. Removing a declaration retains its stored collection.


The `@milo-platform/plugin-ui/workspace` entrypoint provides `OwnedTransport` and `ownedClient` for plugin views shared by desktop and trusted Android bundles. `ownedClient` prefixes operation IDs, sends bounded JSON action arguments and reports rejected actions as `BridgeError`. The host authorizes each operation against the active session and the package's declared capabilities.

## Capability registry

A provider declares `capabilities.provides` and grants `integration.provide`.
Each entry identifies a contract and an exact positive integer version. Each
operation names an owned `Handler.Integrations` handler and can name an owned
editor or dialog action for UI navigation.

```json
{
  "provides": [{
    "id": "example.directory",
    "version": 1,
    "operations": [
      { "name": "find", "handler": "example.addressbook.find" },
      {
        "name": "open",
        "handler": "example.addressbook.resolve",
        "action": "example.addressbook.open"
      }
    ]
  }]
}
```

A consumer grants `integration.call` and includes the exact operations it uses,
for example `"requires": [{"id":"example.directory","version":1,"operations":["find","open"]}]`
inside `capabilities`. Ordinary capabilities use the lexicographically first ready
provider for the requested version and operation. Only the resource reference
contract below permits explicit owner/type selection; callers cannot invoke arbitrary actions. The host can select another provider
on a subsequent call when availability changes. A failed operation is never
retried automatically.

The TypeScript SDK exposes `integrations.available(capability, operation, signal?)`,
`integrations.call<T>(capability, operation, input, signal?)` and
`integrations.open(capability, operation, input, signal?)`. Pass
`{ id, version }` as the capability and a JSON object as the input.
On Go, use `Client.IntegrationAvailable` and `Client.CallIntegration` for operations
that return data. Operations with a declared editor or dialog action require a Workbench
surface and are unavailable to Go callers.

Go providers return `protocol.IntegrationResult`. The host checks a returned
action against the operation's declaration and the provider's owned surface argument
contract. Before dispatch, the trusted Workbench checks the target activation
and invokes through its owner-scoped registry. The isolated UI receives the
value and dispatch status. A trusted integration route from a clean contributed dialog may hand off to a registered editor; dirty, saving, stale or already-transitioning dialogs cannot hand off. Ordinary actions remain modal-isolated, and a failed route leaves the original dialog open. Packages declaring a dialog integration action require an updated host supporting this route. Session tokens and action references stay inside the
trusted host. The separate handler table keeps integration operations
inaccessible through `data.query` and `action.invoke`.

Requests and responses are bounded to 16 KiB and 64 KiB. Calls have a one-second
deadline and are cancelled when either activation ends, the isolated surface
closes or the consumer aborts the request. Linux uses `integration/invoke` over
the existing SDK peer. Trusted Android bundles call the same handler through
the Go service. Both transports use the activation catalog as the registry.

### Resource reference capability

`milo.resource.references` version 1 is the shared peer lookup contract, distinct
from the host-only Knowledge service. A provider declares one entry per supported
`resourceType`, with a read-only `search` handler and an `open` handler
whose action is fixed to an owned editor or dialog. A manifest can declare
multiple types with different handlers and actions. For example:

```json
{
  "id": "milo.resource.references",
  "version": 1,
  "resourceType": "record",
  "operations": [
    {"name": "search", "handler": "example.data.search-record"},
    {"name": "open", "handler": "example.data.open-record", "action": "example.data.open"}
  ]
}
```

A consumer declares the capability and the operations once; this opts into
lookup/open across all active providers of that contract. The request selector
contains `provider` (owner) and `resourceType` (type); the host never falls back
to a different owner or type. Both selectors are mandatory for this capability
and rejected on other capabilities. Search takes `{search}` (1–192 UTF-8 bytes
after trimming by the SDK), and returns up to 24 minimal `{id,name}` matches;
open takes `{id}` and returns the fixed, live-resolved navigation action.
The host checks grants, activation, selector syntax and input. The provider
owns domain-specific validation and existence checks. The SDK
`searchResourceReferences(api, {owner,type}, search, signal?)` and
`openResourceReference(api, ref, signal?)` use the canonical ResourceRef contract.
No peer access to Knowledge graph operations or arbitrary actions is introduced.

An optional third operation, `resolve`, opts that specific resource type into
live metadata disclosure. Its handler must exactly match the owner's declared
`milo.knowledge.resource` resolver and must not have an action. Consumers must
explicitly require `resolve` on the peer reference capability. The SDK
`resolveResource` / `resolveResources` methods use the dedicated UI-only
`integration.resolve` host endpoint, not generic integration.call. A request
contains only explicit refs, up to 8 per host batch (4 parallel), and the SDK
accepts up to 64 per selection. Results preserve order and distinguish
available, authoritative missing, and unavailable; duplicate refs are resolved
once. Missing/failed providers return no title. No cache reads, graph mutation,
relations or body disclosure occur. Platforms without the Knowledge service
reuse its live provider adapter without creating an index.
UI consumers declaring both operations can call
`discoverResourceReferences(bridge.integrations, signal?)`. The host returns a
sorted snapshot of ready providers as `{owner,type}`, including the consumer's
own types when declared. Self-owned search can use the owner-scoped API.
Same-provider dialog handoffs use the authenticated resource open route.
Peer operations still require the regular authorization checks. Discovery never
returns handlers, session tokens or resource data.

Use `ResourcePicker` and `ResourceLink` from `@milo-platform/view/resources`. Picker loaders receive the provider key, normalized query, cursor and abort signal, and return a page with an empty next cursor at the end. Documents pins record cursors to the collection revision in its adapter.
Supply caller-owned discovery, search, labels and selection callbacks; the
shared UI has no SDK or domain dependency. Reopening the picker refreshes the
provider snapshot. Resource identity is always `milo://<owner>/<type>/<id>`;
labels and navigation actions are not identity. Rebuild the host and all
affected plugins together.

Providers can set `indexExcluded: true` on live metadata for an addressable
resource whose content belongs to another public resource. Direct resolution
still returns live metadata. Graph and Search skip the resource, and a change
feed refresh removes any prior index entry and its incident edges.

Resource `open` requests can include a same-provider `context` resource
reference. Providers validate that context against the requested resource
before returning an action anchor. Owned resource editor and dialog actions can
carry this anchor; Workbench consumes it before calling `surface.open` with
the canonical resource arguments. The anchor stays separate from the surface
route and its persisted identity.

### Knowledge content capability

A plugin can declare `resource-content` under its host-only
`milo.knowledge.resource` version 1 capability. The handler takes
`ResourceContentRequest` with an exact owned `ResourceRef`, current revision,
and maximum UTF-8 bytes. Return the same ref and revision, a stable
resource-local `fragmentId`, `kind: "text"` and approved plain text. Set
`partial` for shortened or incomplete projections. For a live resource with
an unsupported projection, return `supported: false`, empty text and no
fragment fields. SDK helpers bound text on a UTF-8 boundary. The separate
`search-content` operation defines what may be indexed locally.

Validate the revision against the domain store. Exclude credentials,
internal configuration, raw editor payloads, and embedded or attached
resources from the projection. For derived values, use only exact current
revisions in the optional `dependencies` array, check the entire dependency
set in the same snapshot, and return the subset that actually contributed.
The host checks consent, provider activation, scope, revision and the wire
budget before transmission.


### Resource type presentation

A resource reference provider can declare `presentation` with a literal
`title`, optional `titleKey` in its existing locale dictionaries and optional
`icon` token from the standard contribution icon set, which includes `table`. Titles are bounded
plain text (160 UTF-8 bytes). The host resolves English/Russian labels with
English fallback and returns them with owner/type and supported operations
in discovery. These are public presentation hints, never authorization.
The picker uses the caller's current locale and a fixed icon mapping; unknown
or missing presentation falls back to the owner/type key and link icon.
No peer manifest access or new storage is required.

## File export

A Linux package with a resource editor can grant `file.save` and declare
`fileSources` with an owned source `id` and two owned data handler IDs, `info`
and `read`. From the isolated editor, call
`bridge.saveFile(sourceID, surface.resource, options, signal?)`. Options are a
JSON object up to 4 KiB. The Workbench checks the requesting editor's current
resource. The backend receives `protocol.FileRequest` with that resource,
options and a sequential byte offset. It returns `protocol.FileInfo` and
`protocol.FileBlock`, interpreting the resource and options within its domain.

The host validates the suggested filename, limits the stream to 16 MiB, checks
byte offsets, opens the native destination chooser and streams into a temporary
file in the destination directory. It replaces the selected destination after
a complete transfer. The plugin receives the outcome without a local path.
Cancellation stops the stream and discards the temporary copy. Android
trusted bundles use the platform's bounded document save and share adapters
when supported by the WebView, with the plugin supplying the content. [Drive behavior](stages/plugins/drive-tasks.md#drive)

## Contacts capabilities

Declare `integration.call` in the consumer manifest and list each operation
under `capabilities.requires` with its exact capability ID and version. Check
availability before offering an action. Search returns an empty array when
there are no matches. A provider may deactivate after the availability check,
so handle unavailable calls.

| Capability (v1) | Operation | Input | Result |
| --- | --- | --- | --- |
| `contacts.recipients` | `search` | `{search}` with name or email terms | Up to 16 `{id, name, email}` entries with distinct addresses. |
| `contacts.recipients` | `find` | `{email}` | Up to 16 matching contacts for an exact address. |
| `contacts.recipients` | `open` | `{email}` | Opens an existing match. |
| `contacts.recipients` | `add` | `{email, name?}` | Finds or creates the sender and opens the resource. |
| `mail.compose` | `draft` | `{email}` | Creates and opens an unsent draft when Mail has a configured account. |

General contact lookup uses the shared resource reference capability with
owner `pavlith.contact` and type `contact`. It returns only IDs and names,
includes contacts without email, and supports name, ID and canonical URI
lookup. Opening a merged ID follows its surviving contact. Recipient and draft
operations below are separate business contracts, not alternative resource
directories.

### Mail and Contacts

Mail declares the recipient operations and Contacts declares the Mail draft
operation. Each activation can operate independently and each provider owns
its input validation, storage and editor actions.
[Contacts usage](stages/plugins/contact.md)

## Initial release profiles

The first public release uses the canonical `plugins` directory in the assigned data root. Incompatible SQLite profile versions stop plugin activation with a schema diagnostic. Use a separate data root for current plugin builds and retain the original profile with the release that created it. [Supported SQLite baselines](stages/desktop/lc13.md#sqlite-baselines)

The runtime management action is `milo.plugins.manage`, the catalog event is `milo:plugins-changed`, and the SDK package is `@milo-platform/plugin-ui`. The canonical isolated UI stylesheet is `@milo-platform/ui/plugin.css`.

## Localizing a plugin

Milo supplies the active locale, `en` or `ru`. Each plugin owns its dictionaries. First-party plugins ship both languages. A third-party plugin can ship only English, and a missing Russian key falls back to English.

1. Create `locale/en.json` and optionally `locale/ru.json`. Use matching keys and positional placeholders in both files.

   ```json
   {
       "name": "Hello World",
       "open": "Open Hello World",
       "greeting": "Hello, {0}!"
   }
   ```

2. Add `localization` to an API v1 manifest. Reference dictionary keys with `nameKey`, `descriptionKey`, or a contribution's `titleKey` or `descriptionKey`. Keep the existing English text fields. IDs still identify contributions and editor resources.

   ```json
   {
       "id": "example.hello",
       "name": "Hello World",
       "nameKey": "name",
       "version": "0.1.0",
       "apiVersion": "1",
       "entrypoints": { "frontend": "frontend/index.html" },
       "localization": { "en": "locale/en.json", "ru": "locale/ru.json" },
       "permissions": ["action.register"],
       "contributes": {
           "editors": [{ "id": "example.hello.editor", "title": "Hello World", "titleKey": "name" }],
           "actions": [{
               "id": "example.hello.open",
               "title": "Open Hello World",
               "titleKey": "open",
               "editor": "example.hello.editor"
           }]
       }
   }
   ```

3. Import the dictionaries into the isolated frontend bundle. Read the initial value from `bridge.surface.locale` or subscribe with `bridge.onLocale`, which immediately delivers the current value and then delivers changes. Existing `onAppearance` listeners also receive `locale`. The bridge keeps the same surface and resource during a language change.

   ```ts
   import { connect, createTranslator } from "@milo-platform/plugin-ui";
   import en from "../locale/en.json";
   import ru from "../locale/ru.json";

   const translate = createTranslator(en, ru);
   const bridge = await connect();
   const unsubscribe = bridge.onLocale((locale) => {
       document.documentElement.lang = locale;
       document.querySelector("h1")!.textContent = translate(locale)("greeting", "Milo");
   });
   // On unmount:
   // unsubscribe();
   // bridge.close();
   ```

4. Include the manifest, dictionaries and isolated HTML in the Linux package. The frontend imports its translations at build time. The host reads dictionary files only for package metadata and backend message references. Each declared dictionary is a UTF-8 JSON object with unique string keys and nonempty string values, up to 64 KiB, under a relative package path. The usual package containment and size limits apply. Validate first-party sources with `task i18n:check` or run `node tools/ai/i18n.mjs --package DIRECTORY` against a developer package.

5. For a trusted APK bundle, embed the same manifest and dictionaries in the Go plugin package and pass them through `plugins.Bundle`. Register the trusted renderer as usual and read the shared `locale` store from its mobile Workbench context. The first-party bottom-navigation destinations use the localized plugin name. See the [Contacts plugin](stages/plugins/contact.md).

The Go SDK also accepts `protocol.MessageRef{Key: "greeting", Args: []string{"Milo"}}` in the optional `TitleMessage` and `DescriptionMessage` fields of notifications and search results. Tasks support `TitleMessage`. Keep the literal fields for consumers that use them. Third-party packages using legacy fields alone continue to work. Milo resolves references within the calling package and preserves the parameter values, including user-entered names. Technical errors and log messages retain their existing contract.

### Consistent settings layout

The shared stylesheet `@milo-platform/ui/settings.css` provides semantic, responsive settings content, group, heading, row, copy, action and select classes. Bundle it into the plugin frontend; do not rely on host DOM or stylesheet inheritance. Use the existing color tokens, plugin-owned translations and platform-appropriate controls. Keep the page title in the host, organize plugin content into groups, and retain touch-sized controls in bundled Android settings. The Mail plugin demonstrates the shared layout. Active desktop plugins with registered settings pages expose shortcuts in Settings → Plugins.

An entry in `contributes.settingsPages` can declare `settingsSections` with a stable section `id`, fallback `title` and optional localized `titleKey`. The desktop host indexes these labels for Settings search and passes the selected ID as `bridge.surface.section`, like `bridge.openSettings(pageID, sectionID)`. The plugin owns the destination and focuses its matching group. Pages without section metadata still appear as whole pages in search.

### Primary Sidebar refresh

Return the refresh Promise from `bridge.onRefresh` so Workbench keeps the control busy until it settles. Old API v1 surfaces can continue to use synchronous callbacks.

A desktop primary view can opt into the host header refresh button with `bridge.onRefresh(listener)`. Register the listener when the view mounts and call the returned unsubscribe during teardown. The Workbench shows the button only while a listener is registered on the authenticated view port. Refresh should reload local view data without resetting navigation or recreating the frame. It is not a request to synchronize remote data. Other surfaces and older packages remain compatible; they do not gain a refresh button automatically. Primary Sidebar visibility remains controlled by the activity bar and Workbench layout actions.

An isolated view or editor reads its presentation string from `bridge.surfaceState` and updates it with `bridge.setSurfaceState(value)`. The host bounds the string to 2,048 characters and scopes it to the plugin view in the desktop profile or the current editor tab. First-party sidebars use `createSidebarPresentation` from `@milo-platform/view/layout` to persist navigation and scroll state and restore scroll after rendering. `subscribeSidebarRefresh` binds the same loader to host refresh and same-activation data notifications and returns a disposer. Plugins keep their resource IDs, validation and queries in their own code. The same activation can request a primary view to reload with `bridge.refreshView(id)`.

### Resource editor titles

A desktop resource editor can call `bridge.setResourceTitle({ en: "Inbox", ru: "Входящие" })` after loading its resource. The host accepts only bounded plain-text EN/RU labels (up to 160 UTF-16 code units each), from the authenticated frame for that exact tab. The contribution title is the initial fallback. Resource identity, owner, editor type, pinning and group membership are unchanged. Locale changes update titles even for inactive tabs. Custom user labels can be supplied as `{ en: label }`; they are not Core translation keys. Legacy packages continue using their manifest title. This optional desktop UI capability does not modify the backend action protocol.

The optional second argument to `bridge.setResourceTitle(title, icon)` changes the same tab’s icon using the host icon vocabulary (`box`, `mail`, `file`, `search`, `terminal`, `tasks`, `trash`, `inbox`, `sent`, `folder`, `contact`, `user`, `building`, `star`). Unknown icon names are rejected. Omitting the icon preserves the current icon. Arbitrary SVG, HTML and image URLs are not accepted. Mail and Contacts share their respective icon mappings between the sidebar and resource tabs. This runtime vocabulary does not change manifest validation.

### Portable UI primitives

Plugins import Button, SearchInput, Segmented and Avatar as named exports from `@milo-platform/ui/button`, `@milo-platform/ui/search-input`, `@milo-platform/ui/segmented` and `@milo-platform/ui/avatar`. For standalone Tailwind surfaces, import `tailwindcss` followed by `@milo-platform/ui/plugin.css`. This shared entrypoint includes the isolated theme, controls, workspace and settings layouts, utilities, and shared UI source directories. Append plugin-specific styles and sources as needed. The SDK Surface remains the host connection and appearance boundary. Labels come from the plugin. Give icon-only buttons accessible names and localized hints.

### SDK Surface

The six desktop plugin entrypoints use `@milo-platform/plugin-ui/ui/surface.svelte`. Pass localized connection labels in `feedback`, or supply custom `loading` and `failed` snippets. The `children(bridge, locale, context)` snippet receives the typed `PluginBridge` and a `SurfaceContext` with the manifest surface and reactive active resources. Route by the manifest's kind and ID and keep domain subscriptions in the mounted view or editor. `onConnected` can return a cleanup callback for connection-scoped work. Surface closes the message port, releases its subscriptions and restores document appearance on teardown. Existing two-argument snippets and custom feedback slots continue to work.

The existing `onAppearance` listener reports the resolved light or dark theme, locale, allowlisted colors and optional `density`. Supported values are `compact`, `comfortable` and `touch`. The shared SDK Surface applies the allowlisted colors and density to the plugin document and defaults to compact with older API v1 hosts. [Appearance and density](DESIGN_SYSTEM.md#styles-and-plugin-compatibility)


### Dirty resource editors

A resource editor can report `bridge.setResourceDirty(true)` while it has
unsaved changes, then clear the flag after durable save acknowledgement, an explicit discard or a return to the original values. Calendar keeps the current draft during data refresh and holds the dirty flag while a write is in flight.
The authenticated frame can affect only its own resource tab; no arbitrary
tab identifier is accepted. Desktop Workbench retains dirty editor renderers
within the same editor group while another tab is focused and uses its
existing close confirmation. This API does not expose a remote Save/Discard
handler; the plugin must save its own content and report success.
It does not guarantee persistence on process termination or renderer relocation.

### External browser requests

The optional `browser.open` permission exposes `openExternal(url, signal?)` to an active plugin UI. The host checks a bounded HTTP(S) URL and returns an authorization only; the trusted desktop Workbench shows the plugin ID and full URL in a native confirmation dialog, checks the activation again, then opens the system browser. One confirmation is active globally. Backend processes, cancelled requests, expired activations, non-HTTP schemes and credentials are denied. No sandbox navigation, remote metadata fetch, or network grant is implied.

### Link metadata requests

The optional UI-only permission `link.metadata` exposes `linkMetadata(url, signal?)`. The trusted desktop controller confirms the exact URL and only then calls the separate host fetch operation (not in the plugin frame allowlist). The host checks the active grant and session, restricts requests to public IPv4 HTTPS on port 443, pins DNS results, disables proxies, cookies, compression and redirects, enforces an 8-second timeout, 32 KiB header limit, 512 KiB HTML read budget and two concurrent requests. Only plain title and description are returned. No automatic fetch, remote images, persistent cache or raw HTML is exposed.

Link metadata additionally returns optional site text (Open Graph site name). After the same explicit confirmation and active-session authorization, successful metadata for URLs without query strings or fragments may be reused from an in-memory cache: 64 entries, ten-minute TTL, activation-scoped SHA-256 keys. No disk cache, errors, URL strings, or network response bodies are retained. The original host is displayed alongside the untrusted site name. Images and favicons are not fetched.

### Federated resource discovery

Resource providers continue to advertise the resource types they can resolve and
search. The trusted Workbench may search several active providers together through
Data. Results keep the owner's canonical `milo://owner/type/id` reference and
can report unavailable providers. Registration follows the activation lease.
Provider discovery and federated search do not grant plugin sessions access to
another owner's records or permission to write through that provider.

# Built-in Modules

| Module | Linux Workbench | Android Workbench |
| --- | --- | --- |
| Settings | Settings dialog | Schema-driven Settings screen |
| Logger | Output tab | Output screen |
| Notify | Toasts, Status Bar badge and Notification Center | In-app toasts, Home count and Notification Center |
| Task | Tasks tab and Status Bar progress | Tasks screen and Home count |
| Action | Command Palette, menus and shortcuts | Search, system destinations and contextual actions |
| Search | Provider search in the Command Center | Provider search in the Search screen |
| Plugins | Local packages, activation, supervised backend processes and isolated Workbench UI | Desktop only |
| Knowledge | Native storage and provider registry (no UI or plugin bridge yet) | Not registered |

## Common lifecycle

The Go lifecycle manager in `core/lifecycle` runs explicit registrations from `services/system`. Desktop adds Plugins and, when a data directory is available, Knowledge to the same manager. Logger depends on Settings for its minimum level. Logger also depends on Action for the Output command. Task depends on Logger and Notify for diagnostics and outcomes and Search for task history. Settings, Notify, Action and Search have no declared dependencies.

| `module.Definition` field | Contract |
| --- | --- |
| `ID string` | Stable, unique, nonempty name without whitespace or control characters. |
| `Dependencies []string` | IDs that must be running before Start. Repeated dependency IDs are rejected. |
| `Start func(context.Context, *module.Scope) error` | Acquire resources and record disposers as each acquisition succeeds. The context spans the module's running lifetime. |
| `Stop func(context.Context) error` | Stop work within the shared shutdown deadline. Must tolerate partial startup. |

Bind concrete Go methods to these fields at registration. Dependency IDs describe ordering. Constructors receive the actual typed service interfaces. The manager copies dependency lists. `Lookup(id)` and `Inventory()` return independent lifecycle snapshots containing ID, dependencies, state and the latest error text. Inventory is sorted by ID.

The first start or shutdown closes registration permanently. Start checks the whole graph for missing dependencies and cycles before invoking any callback. It traverses module IDs and each dependency list in lexical order, starting each dependency before its consumer. States progress from registered to starting and running. Stop and rollback visit attempted modules in reverse order, moving through stopping to stopped or failed. Modules that were never attempted stay registered.

All registered built-ins are essential. On error or cancellation during startup, the manager cancels the lifetime context, stops the partially initialized module and rolls back earlier starts with a fresh five-second cleanup budget. Start returns joined initialization and teardown errors. Shutdown cancels the running context, waits for any active start and shares one teardown result across calls. A caller with a shorter deadline can stop waiting. Ordinary teardown uses the first shutdown caller's context with a five-second cap. Stop functions and disposers must cooperate with cancellation, including when earlier callbacks have consumed the budget. A blocked in-process goroutine can outlive a deadline. Lifecycle transitions and errors are recorded through `slog`.

### Owner-scoped cleanup

Each attempted start receives its own scope. Use `scope.Add(func(context.Context) error)` for event unsubscription, action removal, or cancelling and joining a worker. Successful registration transfers responsibility to the scope. If registration is rejected, the caller still owns the resource. Before calling Stop the manager closes that scope to new registrations. It then runs all accepted disposers once in reverse registration order, including after Stop errors. Dependencies retain their resources until their own turn.

Settings binds schemas and observers to scopes. Cleanup removes live registrations and preserves stored overrides for a later activation. Task binds each owner handle to a disposer. It stops accepting work from that handle, signals active tasks, and waits within the shared budget. Other owners continue running. Go action and provider registrations take the producer scope and cancel active calls on disposal. The Workbench Contribution Registry binds frontend registrations to an owner and rolls back failed registration batches. Owner cleanup goes through the Editor Manager before releasing editor contributions. The Go Module Manager continues to own host startup, shutdown and scope disposal. [Workbench integration](WORKBENCH.md#system-modules)

## Implemented services

### Settings

`Register(scope, owner, schemas...)` validates a batch of owner-namespaced schemas. Supported kinds are enumerated choices and booleans. A schema declares an ID, category, label, description, default and the allowed choices when applicable. `Get` and `List` return copies of effective values and override flags. `Set`, `Reset` and `ResetCategory` check ownership, validate values and commit before publishing changes. Trusted consumers can use `Observe(scope, id, fn)`. The observer receives the initial and subsequent values in order. It must return promptly and avoid reentering Settings. The trusted Settings facade can write the Settings and Logger schemas.

The version 1 document holds durable overrides. Linux uses `${XDG_CONFIG_HOME:-$HOME/.config}/milo-platform/settings.json`. Android uses `milo/config/settings.json` inside the app-private files directory. Android may persist the optional `mobileThemeMigrated` marker in the same document. [Theme migration](stages/mobile/system-modules.md#theme-migration)

```json
{
  "version": 1,
  "values": {
    "settings.appearance.theme": { "text": "dark" },
    "settings.general.notification-toasts": { "enabled": false }
  }
}
```

Writes sync a private temporary file in the same directory and rename it atomically. A missing file uses defaults. Milo renames a malformed file with an `.invalid-<UTC timestamp>` suffix and recovers defaults. Invalid entries in an otherwise usable document fall back to their schema defaults. A newer version remains intact and opens with read-only defaults. Each profile expects one writing Milo process. Store credentials outside Settings.

### Logger

`For(owner)` returns a standard `*slog.Logger` with an owner-scoped handler. The handler captures startup records, forwards sanitized records to the original console sink and retains the latest 300 records in memory. Each record contains a timestamp, severity, owner, message and bounded structured fields. Settings updates the capture threshold in place. The threshold starts at Info until the Logger module loads the persisted value.

The handler redacts recognized credential keys in attributes and nested values, plus common credential patterns in strings. Callers still keep secrets out of messages and fields. `List(Filter)` takes a minimum level, owner and case-insensitive message query. `Clear()` clears the retained records. Output handles live inserts, evictions and clears. It also searches rendered fields. Milo writes no log files.

### Notify

`Publish(owner, Message)` creates a stable ID and stores a timestamped Info, Success, Warning or Error notification with a title and an optional plain-text description. `List`, `MarkRead`, `MarkAllRead`, `Dismiss` and `Clear` operate on the last 100 in-app records. The Workbench shows new publish events as Sonner toasts when enabled. A snapshot restores the center without replaying earlier notifications as toasts. Do Not Disturb uses the notification-toasts setting and dismisses active notification toasts while inbox delivery continues. This stage delivers notifications inside the Workbench. The Wails OS notification service can supply an optional delivery route for a future consumer.

Producers can attach up to five action references with optional string arguments. The Workbench resolves IDs through Action using the notification owner. The inbox shows missing, disabled and unauthorized actions as unavailable, and each toast can show the first enabled action. Invocation rechecks the reference, context, ownership and arguments. Opening a task from a notification uses the same Tasks action as the Command Palette and Status Bar. Read, dismiss and clear are independent inbox operations.

### Task

`AttachOwner(scope, id)` binds one trusted activation to a task owner. `Owner.Start(Options, Operation)` starts a Go goroutine with a cancellation context and a progress reporter. `Options.ID` is relative to the owner. Each execution also has a run number so a stale UI command cannot cancel a later run that reuses the ID. Duplicate active IDs, invalid progress and updates after the operation exits are rejected. Report a fraction between zero and one, or `nil` for indeterminate work. Frequent progress updates coalesce on a 50 ms interval.

`List()` returns active and completed snapshots. The module tracks up to 64 concurrent operations and 50 recent terminal outcomes. `Owner.Cancel(id, run)` scopes cancellation to the owning activation. The trusted Workbench can request cancellation of any active cancellable task. Cancellation signals the context and leaves the task Running until the operation returns. If cancellation wins before finalization, the task ends Cancelled. Otherwise it ends Succeeded or Failed exactly once. Failure reports a safe summary and logs the error type. Failures notify the user, successful runs can opt in, and routine progress stays in the Tasks view. The Tasks tab filters status and updates elapsed time only while visible. A cancel request remains pending until the Go projection acknowledges it or the run ends. Snapshot reconciliation stays active while the Desktop Status Bar or the Mobile Home or Tasks screen subscribes.

`Owner.Stop(ctx)` closes the owner immediately and joins its operations within the caller's budget. Owner activation can be reattached after its previous operations release their resources. Shutdown is cooperative. A Go operation that ignores cancellation can continue running after the deadline expires.

The Workbench's Tasks projection periodically reconciles with the Go snapshot while subscribed: 1 second while active and 15 seconds while idle. This covers delayed or missing final updates when no later event exposes a revision gap. [Background policy](PERFORMANCE.md#background-policy)

### Action

Register an owner-namespaced ID, localized title, optional description, icon, category and shortcut binding. Actions can require context flags and provide availability, enablement and argument validators. The registry exposes lookup, list, invocation, individual disposal and owner cleanup. Duplicate IDs fail registration. Local presentation can resolve titles from live state, as with pane toggles.

A reference carries an ID and an optional string-to-string argument map. Dispatch limits it to 16 keys and 512 UTF-8 bytes per value. An action without a validator accepts no arguments. The trusted Workbench can dispatch a user-selected action directly. Menu, activity, search and notification references carry their producer owner and must match the target owner or an explicit delegate. The Tasks navigation action allows references from any owner so task producers can open Tasks on either Workbench. Go rechecks its action state, context and arguments before running the handler. Cancellation uses the invocation or owner lifetime. Go routes handler failures to Logger with a safe error for the Workbench. The Workbench reports action failures in the current shell. Use Task for long-running operations.

Go producer registration and cleanup stay inside the host. The generated Action facade exposes `List` and `Invoke`. Go metadata carries icon identifiers, localization keys and binding data. Frontend components and executable handlers remain local. [Shortcut routing](WORKBENCH.md#groups-and-keyboard)

### Search

Register an owner-namespaced provider ID, localization key for its label, optional scope, maximum results and timeout. A query handler receives the bounded limit and cancellation context. Results have stable IDs within the provider, titles and optional descriptions, icon and resource references, and action references with data arguments. The registry stamps owner and provider IDs and validates the result envelope. The Action dispatcher validates the target's argument schema when selected.

The Workbench has local Actions, Editors and Settings providers. Settings results open the matching category. Android filters out the Desktop editor status preference. Editor results use the existing Editor Manager. The Go Tasks provider searches the bounded in-memory Task service. Search exposes native provider metadata and one cancellable call per Go provider through generated bindings. The Workbench debounces native queries by 120 ms and merges provider groups as calls complete. Groups sort by provider ID and preserve provider result order. Each group has at most 25 results and the displayed batch has at most 80. A timeout or provider failure affects only its group. Changing the query or closing the dialog aborts existing calls and invalidates the request. Provider removal cancels owned queries. Go providers must observe cancellation to release their own work promptly.

### Audio

Audio registers the profile preference `audio.preferences` with Settings and attaches an owner to Task for model downloads. Its Desktop Wails facade exposes preferences, provider discovery, connectivity diagnostics, dictation, synthesis, streaming and model management. Secrets go to the OS credential store. Audio resolves the configured STT, TTS and realtime routes independently. One bounded streaming operation can exchange PCM frames and transcript events at a time. Disabling Audio, changing preferences or stopping the module cancels its operations. A model download runs under its Task owner, reports progress and publishes verified bytes atomically. [Audio stage](stages/desktop/audio.md)

### Plugins

The Plugins module depends on Action, Search, Logger, Notify, Settings and Task. It supervises installed subprocesses on Linux and invokes trusted bundled Go handlers directly on Android. Native registrations and task owners belong to a Go scope for each activation. Both Workbenches register their UI through the Contribution Registry, close owned editors through EditorManager and release the activation after deactivation or rollback. The module stops active sessions during Go host shutdown. Android Activity recreation reconnects to the current session catalog. [Package, SDK and permissions](PLUGINS.md) · [Android lifecycle](stages/mobile/native-integration.md)


## Verification

The focused scenarios in `services/*/*_test.go` cover settings persistence and recovery, notification publication and dismissal, structured logs, determinate and indeterminate progress, terminal outcomes, cancellation and owner cleanup. `desktop/modules_test.go` and `mobile/paths_test.go` exercise production registrations, private preferences, startup rollback and cooperative shutdown. The frontend suites exercise the dispatch contract, scoped keyboard routing, dirty-editor close, catalog synchronization, progressive search and stale response rejection. [Core 0.0.1 results](stages/desktop/core.md#stage-10-verification)

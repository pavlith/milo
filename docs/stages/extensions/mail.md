# Stage 11 — Cross-platform Mail extension

[Roadmap](../../ROADMAP.md) · [Extension contract](../../EXTENSIONS.md) · [Android Core](../mobile/android-core.md)

## 11.0 — Donor inventory and migration boundaries

The available donor is [pavlith/petchkin at 93346357](https://github.com/pavlith/petchkin/tree/93346357dec896cb3fa1818bafae986990b1db93), the dev revision inspected on 2026-12-03. It is an Aerion-derived standalone Go/Wails/Svelte application with Go module path `github.com/hkdb/aerion` and an Apache-2.0 license. Do not copy the full donor application or its Wails host into Milo. Preserve provenance, applicable license texts, copyright/NOTICE material and identify modified files when importing donor source. Milo's existing MIT core remains separate from the donor-derived code.

The first delivery should be a local, explicitly trusted Mail extension for Linux and a trusted bundled extension for Android, with shared Go logic. No live mail account, real user profile or provider credential is needed for automated tests.

| Donor area | Migration boundary |
| --- | --- |
| `internal/account`, `internal/folder`, `internal/message`, `internal/draft` | Portable domain models and stores; audit dependencies before import. |
| `internal/database` | Extension-private SQLite and mail-specific schema; select only necessary migrations. No Core DB or in-place conversion of an existing Aerion profile. |
| `internal/imap`, `internal/smtp`, `internal/email`, `internal/sync` | Reuse protocol, parsing and sync logic behind cancellable Mail services. Start with generic IMAP/SMTP and TLS. |
| `internal/credentials`, `internal/keyring`, `internal/crypto`, `internal/oauth2` | Separate credential and authentication adapters. The donor's Linux keyring and encrypted DB fallback must not be assumed appropriate on Android. No secret values in frontend storage, logs, search results or notifications. |
| `app/`, `internal/platform`, `internal/appstate`, `internal/notification`, `internal/logging` | Do not transplant standalone application lifecycle, window state, notification or logging implementations. Use Milo contracts and narrow adapters. |
| Donor Contacts, Calendar, CardDAV, PGP/S/MIME | Deferred until the first Mail workflow is functional; no new Core modules. |
| `frontend/src/lib` | Reuse portable domain presentation logic where appropriate; replace standalone bindings and desktop window controls with the existing extension SDK and platform-specific compositions. |

The donor currently uses modernc.org/sqlite, emersion IMAP/message/SASL packages, zerolog and an OS keyring dependency. Confirm the selected subset and Android compilation before adding dependencies to the shared build. Do not simply copy the donor go.mod/go.sum or its platform integrations. The donor's SQLite connection defaults (up to 12 open connections and per-connection cache settings) need review against a measured mobile workload rather than wholesale reuse.

## Concrete SDK gaps

- API v1 `sdk/go/extension.go` handles activation, actions returning errors, search results and cancellable tasks. It does not expose a general domain response for paginated accounts, folders, message lists, content or drafts.
- The TypeScript MessagePort SDK exposes logging, notifications, action invocation and theme preference. The trusted Workbench Call facade currently bounds requests to 16 KiB, and the subprocess wire frame has a 256 KiB limit. A Mail data surface needs bounded, cancellable request/response semantics rather than encoding message bodies as action arguments or search results.
- The core EditorRegistry already supports opaque resource references, but existing extension manifest editors and editor-action registration are singleton-oriented. Extend only the relevant owner-validated resource contract for opening messages and draft instances. Keep EditorManager authoritative for protected close and resource identity.
- Preserve the existing Linux opaque-origin iframe boundary and Android trusted bundled UI. No generic privileged Wails proxy for extensions, no external Android iframes, no exposure of activation tokens to child frames. Backward compatibility of the existing Hello World API v1 package is an acceptance requirement.

## Implementation sequence

| Increment | Deliverable |
| --- | --- |
| 11.1 | Minimal portable Mail package, extension-private storage and explicit credential contract. Introduce only the bounded owner-scoped data and resource operations required by a local read-only fixture; prove both Linux subprocess and Android bundled transports with existing SDK tests. |
| 11.2 | Generic account setup and durable account/folder/message repositories, protocol connections and manual cancellable IMAP synchronization. Use test servers or controlled fixtures and correct UID/UIDVALIDITY identity. |
| 11.3 | Mail activity, folder view and message resources on Linux; mobile destinations and full-screen message resources on Android. Paginated lists, real unread state and local search. No duplicate domain stores. |
| 11.4 | Drafts, composer, SMTP delivery and attachment handling. Dirty-close protection, correct recipient/identity selection, explicit send confirmation and failure recovery. |
| 11.5 | Foreground sync, task progress/cancellation, notifications and scoped performance/compatibility verification. Consolidate real device and Desktop acceptance. |

Prefer a separately buildable `extensions/mail/` module, using the existing independent Hello World and bundled registration pattern. The final package name, exported types, migration shape and any additional SDK method names should be selected with the first concrete vertical slice, not specified speculatively in Core.

## Acceptance and current limitations

Stage 11.1 uses an extension-private database and a synthetic local mailbox. The baseline at `e9e94a6` passed Linux and Android arm64 CI, including Linux Mail packaging and the Android APK label check. Physical Android acceptance and the wider desktop regression in 10.3.6.6 remain open. [Linux CI](https://github.com/pavlith/milo/actions/runs/47111625397) · [Android CI](https://github.com/pavlith/milo/actions/runs/47111625310)

The first Mail release should establish a real read/write mail workflow through the shared extension implementation, with verified Linux and Android builds, clear capability limitations and no provider-specific secrets in source or build artifacts. OAuth provider integrations, full donor-profile migration, Marketplace, push delivery and persistent Android background sync are later work. System Back, OS notifications and WebView-dependent export/sharing retain the documented Android limitations.


### 11.1 first increment — private storage foundation

An independent `extensions/mail/` Go module now defines Mail's initial account/folder/message schema, cancellable bounded list reads, a plaintext message read and an explicit credential storage interface. Synthetic tests cover pagination, scope, persistence, cancellation and schema rejection. The SQLite dependency is selected from the donor, without importing donor source or attaching it to Core. Verification of dependency resolution, tests, and Android compatibility is pending. The manifest, secure credential adapter, bounded SDK data transport and resource registration remain open; 11.1 is not complete. No new runtime contribution is enabled while the Core Android CI baseline remains unconfirmed.

### 11.1 second increment — bounded data transport and Mail handler

Added the opt-in owner-scoped `data.query` permission, a 16 KiB request and 64 KiB JSON response boundary, shared Go SDK dispatch for subprocess and bundled transports, and the Linux MessagePort UI SDK query helper. Mail has a shared backend handler and standalone command for private storage reads. API v1 and the existing Hello World declarations are unchanged. Added protocol and bundled host tests; execution remains pending CI. The Mail module is not yet attached to the Android application or packaged for Linux; account/folder listing, fixture UI, resource editor registration, and native compilation remain open. No credentials or real mail are provisioned.

The independent Mail tests and static checks are now part of Linux verification, and Android CI explicitly cross-compiles the Go backend for arm64. Added a handler lifecycle and fixture integration test. These are verification gates, not recorded passing results; the Android application still does not bundle Mail.

### 11.1 third increment — Linux developer package and local Inbox

Added a local Linux amd64 manifest and package task, an isolated Svelte/Tailwind frontend following the Hello World shadcn-svelte Button pattern, paginated folder and message reads, and an explicit idempotent demo action. The demo account uses reserved IDs and example.invalid addresses; nothing is inserted on activation or transmitted to a server. Message content is rendered as plaintext within the singleton Mail editor. The first package is not yet a full resource editor or Android bundle. Build, install, activation and native smoke verification are pending. Do not mark Stage 11.1 complete until transport tests and both platform build paths are verified.

### 11.1 fourth increment — trusted Android arm64 registration

Mail is registered in the Android composition with an owned destination, singleton editor and the same Go handler and private storage as Linux. The mobile UI uses the active Workbench session and the existing owner-scoped data query API. It supports explicit demo creation, folder/message paging, and local plaintext reading. The prior independent backend cross-compilation passed on a813add; this new bundled APK integration still needs a fresh CI build and physical-device smoke test. The Linux package build is now part of the hosted Linux verification task. Separate resource tabs and real accounts remain open.

The Linux package task checks required files and execute permission and prints the absolute installation directory. The host distinguishes missing package files from invalid types and permissions. The package check and diagnostic regression passed in Linux CI at `e9e94a6`. [Linux CI](https://github.com/pavlith/milo/actions/runs/47111625397)

### 11.1 fifth increment — read-only message resources

Mail opens a message in a Workbench tab on Linux or a full-screen Android resource. The editor uses a reference with the folder and local message ID and reads plaintext through the existing owner-scoped query. Reopening the same message in one group focuses the existing tab. Message tabs are session-local and close with their extension. Both platforms reload the mailbox when returning to its remounted editor.

Local verification passed for the Linux production build, Mail and Hello World packages, Go host and SDK tests and static checks, Workbench type checking and all 115 frontend tests. The independent Mail backend and trusted bundle registration cross-compiled for Android arm64. The host regression covers resource ownership, argument shape and size, singleton compatibility and deactivated sessions. In an isolated X11 session, Milo installed and activated Mail, created the demo mailbox, read two separate message tabs, reused the first tab when reopened and removed all Mail tabs at deactivation. Installation, activation and the singleton editor also worked for Hello World in a fresh X11 profile.

The updated arm64 APK passed package verification and a Mail smoke test on an Android 16 emulator. The test activated bundled Mail, created the demo mailbox, read two separate full-screen messages and used the App Bar Back control to return to the Inbox. The open message survived background/resume and screen rotation. The demo mailbox remained available after deactivation and reactivation. [APK checksum and emulator details](../mobile/android-core.md#local-emulator-smoke-on-2026-12-03)

Physical-device acceptance remains open.

### 11.2 first increment — account storage and IMAP Inbox sync

The private SQLite schema migrates existing profiles to v2 and keeps the demo mailbox. IMAP settings store the address, server, port and login. The sync reads a password through the `CredentialStore` interface using the local account ID. The Go backend supports password login over verified implicit TLS, with port 993 as the default. It reuses the donor's `go-imap` and `go-message` dependencies without importing donor source.

The cancellable sync opens `INBOX` read-only and caches the newest 50 messages with bounded plaintext previews. It updates read flags and preserves local row IDs for matching UIDs within the same UIDVALIDITY. A UIDVALIDITY change replaces the cached mailbox generation and invalidates the old message references. The store applies the snapshot in one transaction after a successful fetch. [IMAP UID and UIDVALIDITY](https://www.rfc-editor.org/rfc/rfc9051.html#section-2.3.1.1)

The loopback TLS fixture tests migration, verified TLS, invalid credentials, bounded fetching, cancellation, competing syncs, read flags, UID reuse and reading synced mail through the existing SDK data handler. Mail tests, race tests, static checks and the Android arm64 cross-build passed. The rebuilt Linux package passed JSON-RPC activation, demo creation, message reads and shutdown in a fresh profile.

### 11.2 second increment — Workbench account setup and manual sync

Linux and Android share an account form, saved-account list, password update and manual **Sync Inbox** and **Cancel sync** controls. The Linux backend uses the default unlocked Secret Service collection. The Android bundle uses Wails encrypted storage backed by Android Keystore. Account metadata stays in the extension's SQLite database. Credential values travel only during account creation, password replacement and IMAP sign-in. Account actions return promptly and retain operation state in the activation, so the Mail editor can show the status after reopening. Deactivation cancels the operation.

The rebuilt Linux package passed account save, password retrieval after backend restart, verified TLS sync, password update, authentication failure with cache retention and cancellation against a controlled loopback fixture. The same fixture opened a synced letter through the native X11 Workbench with an isolated Secret Service collection. Mail race tests cover rollback after a failed keyring write, duplicate account handling, sanitized status replies and cancellation ownership.

The verified arm64 APK passed account save, TLS Inbox sync, opening a synced message, repeating sync after process restart and cancelling a stalled sync on an Android 16 emulator. The isolated emulator trusted the fixture CA through its system trust store. The local Android build refreshes the frontend on every run because Wake's frontend cache covers `frontend/` and the trusted bundles import sources under `extensions/`.

Stage 11.2 is complete for the verified manual Inbox workflow. Physical-phone acceptance and Stage 11.3 local search remain open.

### 11.3 — read-state and starred mail operations

The shared Mail backend and desktop/Android UI now support read/unread, automatic mark-read on first opening, starred messages, folder-level cached unread counts, per-message actions and bounded bulk read-state changes. Mail uses real IMAP Seen/Flagged operations with UIDVALIDITY and confirmation before updating the cache; demo messages are changed locally. Schema v4 adds a flagged column and partial indexes. The existing job lifetime and revision invalidation are reused across surfaces. The newest-50 INBOX cache limit remains, so displayed counts and filters cover cached messages only. Unified Inbox, offline flag queue, wider folder sync and SMTP remain separate work. Regression tests cover flag writes through a controlled TLS fixture, cache retention on failure, stale identity, pagination, folder scope, persistence and job revision. Execution of Go tests, platform builds and graphical acceptance remains pending; no fresh CI claim is made.

### 11.3 — real IMAP folders and Unified Inbox

Added LIST-based folder discovery, per-folder manual synchronization, a virtual chronological Unified Inbox and a same-account reader destination picker. SPECIAL-USE roles are localized; UIDVALIDITY and stable local folder identities are preserved. Schema v5 stores folder metadata and a receipt-time index. Native UID MOVE is used only when advertised; no unsafe expunge fallback or permanent deletion. Remote destination caches refresh on explicit sync. The 50-message window per folder and 200 selectable-folder catalog limit remain. Cross-account bulk operations are intentionally unavailable in the unified view. Added regression tests for unified ordering, scoped mutations, catalog discovery and remote move. Compilation, full tests and Linux/Android visual acceptance remain pending.


### 11.4 — Composer, Drafts and SMTP

Implemented local versioned draft storage (schema v6), account-level SMTP
settings with separate secure credentials, shared desktop/Android composer,
draft and sent-history navigation, reply/forward from cached plaintext, and
explicit SMTP submission with durable acceptance/uncertainty state. Resource
editors can report dirty state to existing Workbench close protection.
No automatic retry after uncertain delivery. Local sent history is not IMAP
Sent; server-side drafts, reply-all/threading, attachments, rich text and
OAuth2 remain separate work. The bounded action transport limits the body
to 5,000 bytes and serialized draft to 8,192 bytes. Tests cover draft
persistence, stale versions, restart recovery, Bcc omission, UTF-8
transport and dirty state. Full platform builds and actual SMTP acceptance
are not verified by this change.

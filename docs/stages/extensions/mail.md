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

The current inventory is preparation only; no Mail code, dependencies, databases or account credentials have been imported. The M09–M10 Android label correction has been committed; final corrected APK CI and physical device acceptance remain open. Desktop final native checks remain in 10.3.6.6. Begin the first Mail implementation against a green Core baseline. Keep changes in dev and preserve the two-branch policy.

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

The Linux package task now checks required files and execute permission and prints the absolute installation directory. The host distinguishes missing package files from invalid types and permissions. Added a focused diagnostic regression test; CI verification pending.

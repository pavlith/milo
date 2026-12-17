# Aerion-inspired Mail backend migration

Reference: https://github.com/hkdb/aerion/tree/7f50a6260905c31099033bdaad01d1e74456d895 (Apache-2.0).

Keep the Milo plugin runtime, resource IDs, knowledge index, SQLite ownership,
credential store and existing Go dependency versions. Do not embed Aerion's
Wails v2 application, extension registry or database. Port domain code
selectively and record upstream revision, source paths, modifications and
Apache-2.0 notices for each copied or adapted source file. This initial
transport consolidation is a refactor of existing Milo code, not copied
Aerion source.

## Backend sequence

- M01a — consolidate authenticated IMAP session setup for sync, flag writes
  and move. Preserve verified TLS, cancellation and UIDVALIDITY checks.
- M01b — account-scoped exclusive connection leases (one per account), NOOP
  health checks, two-minute idle expiry and invalidation on credential or
  account changes. Inspired by internal/imap/pool.go; native implementation
  for Milo's serialized account operations. No donor source copied.
- M02a — retain previously downloaded messages; reconcile older cached UIDs
  and flags in batches of 250. Apply upserts, confirmed remote deletions and
  index changes atomically. Keep the existing private SQLite schema.
- M02b — durable per-folder forward UID checkpoints (SQLite v2); bounded UID
  SEARCH and body fetch batches. Resume pending bursts after restart. Never
  advance after an incomplete fetch or failed transaction.
- M02c — optional CONDSTORE deltas for folders with at least 2,000 cached UIDs;
  independent UID SEARCH deletion reconciliation, full fallback and every
  tenth cycle full reconciliation. SQLite v3 stores uint64 MODSEQ as text.
  Inspired by Aerion internal/sync/condstore.go; native implementation.
- M02d — reverse UID history scan, up to 100 live candidates per successful
  catch-up cycle. Persist the reverse cursor atomically with the forward
  cursor and messages; skip cached bodies and retain resource IDs. Folder
  pagination orders by UID; unified inbox orders by receipt time, UID, ID.
- M03a — activation-owned single background worker; oldest-sync-first folder
  queue, five-second checkpoint continuation, one-minute INBOX and five-minute
  other-folder refresh. Foreground operations preempt background sync; preserve
  manual job status and refresh the UI through its existing revision counter.
- M03b — dedicated read-only INBOX IDLE watchers (up to eight concurrent
  accounts), coalesced wake signals, generation-aware acknowledgment and
  polling fallback. Account setting/password edits cancel their watcher.
  Native implementation using go-imap, inspired by Aerion internal/imap/idle.go.
- M03c — shared retry policy for sync and IDLE; independent per-folder
  transient backoff with jitter (15-second base, 15-minute cap), account-wide
  authentication/TLS certificate block, manual recovery and settings reset.
  Expose sanitized per-account health through the existing status contract.
  Retry state is activation-local; persistent UID checkpoints remain authoritative.
- M04a — bounded MIME preview parser, separate plain/HTML alternatives,
  BODYSTRUCTURE section descriptors, Message-ID/References hints and private
  MIME metadata cache (SQLite v4). Native implementation inspired by Aerion
  internal/sync/parse.go; no donor source copied. Existing v3 messages retain
  their previews; later on-demand hydration will populate missing MIME rows.
- M04b — strict parsed-tree HTML projection, allowlisted formatting, no URL-bearing
  attributes, blocked images and links, bounded output, plaintext fallback and
  shared sandboxed reader with deny-by-default CSP. Sanitizes on read; no raw HTML
  in the reader or knowledge projection. Uses x/net/html v0.60.0, aligned with the pinned Wails release.
- M04c — explicit message hydration (up to 1 MiB raw, existing reader body
  projection limits), verified UID/UIDVALIDITY section downloads (8 MiB decoded,
  12 MiB encoded), private 64 MiB FIFO attachment cache, digest-scoped chunked
  FileSource exports, and shared reader actions. Existing native desktop save
  and Android document export/share are reused. SQLite v5. First 32 attachment
  descriptors are returned in the bounded status projection; large and
  multipart-container attachments need further support.
- M04d — message-scoped, unambiguous CID resolution, existing on-demand
  attachment preparation, local-only bounded PNG previews and sandboxed
  reader insertion. PNG/JPEG/GIF (static first frame); WebP/BMP remain
  downloadable. Uses ResourceMedia raster allowlist and chunk limits, not
  a new public resource provider. No external images or donor data URLs.
  Reference internal/email and internal/sync/parse.go.
- M05a — indexed account-scoped conversation membership derived from exact
  Message-ID, In-Reply-To and References hints, including missing ancestors
  and late historical arrivals. SQLite v6 backfills existing MIME rows;
  keys update transactionally and cascade on removal. Read-only bounded
  conversation pages (20 items, up to 501 discovered members), shared
  expandable reader and existing message navigation. No subject-only merge,
  persistent synthetic thread resource, or cross-account grouping.
- M05b — SQLite external-content FTS5 (v7) with transactional triggers,
  shared Unicode token boundaries, prefix queries, weighted BM25, ranked
  folder/unified paging and plaintext snippets. Workbench search provider
  returns canonical message references; resource picker retains metadata-only
  matching. No private message body copied into the global graph index.
- M05c — account-scoped IMAP CREATE, leaf RENAME, empty-leaf DELETE,
  SUBSCRIBE/UNSUBSCRIBE, delimiter and subscription metadata (SQLite v8).
  Verify a fresh catalog after mutation; preserve renamed folder identity
  and message identity only for matching UIDVALIDITY. Recreating the old
  name allocates a distinct folder ID. Protect SPECIAL-USE/INBOX and parent
  folders. Use the existing foreground job and pool; do not retry mutations.
  Shared folder management UI requires exact deletion confirmation.
  Nested names are supported; subtree rename/delete and a fully nested
  navigation tree remain follow-up work.
- M06 — SMTP compose, drafts, reply/forward, attachment sending and reliable
  send reconciliation (never blindly retry ambiguous submission).
- M07 — account authentication, OAuth and provider-specific discovery.
- M08 — calendar invitation integration and shared Contacts contracts.
- M09 — optional PGP/S/MIME, security and performance validation.

Calendar will be a separate Milo plugin. Contacts remains the existing
contact provider; avoid a second contact database in Mail. Extract shared
DAV/auth helpers only when actual consumers justify them.

## Verification

Run go -C plugins/mail test ./..., go -C plugins/mail test -race ./...,
task mail:verify and task mail:android-check in the Milo development
environment. M01a/M01b do not change SQLite schema, plugin RPC, manifest, frontend or
sync window. A later parallel sync engine may raise the per-account limit.

M02b retains a latest-50 initial bootstrap, then discovers up to 250 new UIDs
per bounded sync (body fetches of 50). Pending arrivals remain behind the
persisted cursor for the next sync. Historical backfill begins after bootstrap and forward catch-up; migrated
v1 cache gaps are also eligible. The reverse cursor reaches one at completion. Cached reconciliation remains linear in local UID count, but CONDSTORE
reduces transferred flag records on supporting large mailboxes.

- M06a — native SMTP submission transport (mandatory verified TLS/STARTTLS, advertised PLAIN or LOGIN, SMTPUTF8 gating), separated RFC822 builder, durable per-attempt Message-ID and delivery receipts (SQLite v9). Explicit final 4xx/5xx rejection is retryable manually; ambiguous DATA results never replay. Provider-created Sent copies remain discoverable by existing IMAP synchronization. No automatic IMAP APPEND or delivery claim beyond SMTP acceptance.

- M06b — structured private envelope headers without Bcc, local Reply/Reply All/Forward draft builder, account-scoped source verification, deduplicated visible recipients, bounded plaintext quoting and server-owned threading headers (SQLite v10). Original attachments are not automatically forwarded; source metadata survives message deletion. Existing cached messages without structured headers require explicit hydration before replies. No automatic sending.

- M06c — draft-scoped staged file import using SDK validation and 4 KiB chunks, SQLite v11, versioned attachment edits and incomplete-upload submission guard. Explicit cached forward attachment copying; shared composer file input. Bounded multipart/mixed generation with RFC 2231 filenames and 76-column base64, server SIZE preflight. Direct Drive selection and larger streaming files remain follow-up work.

- M07a.1 — shared SDK OAuth public-client primitives (S256 PKCE, single-use callback state, bounded token exchange, refresh rotation preservation), explicit XOAUTH2 in IMAP and SMTP, auth-mode-aware pool keys. Password flow remains default. No provider registration, callback listener, token persistence or UI account linking yet; transport switches are not exposed through RPC. M07a.2 will connect registered Google/Microsoft clients and secret-backed account binding.

- M07a.2 — shared SDK Google/Microsoft provider registry, desktop loopback callback, Linux system-browser linking using registered client IDs, verified IMAP account creation and reconnect. SQLite v12 stores provider and opaque credential ID only. Existing CredentialStore persists OAuth records; serialized refresh, fixed provider hosts and OAuth-aware credential resolution across IMAP/IDLE/SMTP. No Android linking or bundled provider registrations yet. Follow-up M07a.3: provider-specific refresh recovery and revocation tests, native callback integration, credential lifecycle hardening.

- M07a.3 — durable refresh intent (SQLite v13), conservative crash/rotation recovery, explicit rate-limit classification and account reconnect status. Serialized refresh persists the rotated token before clearing the marker; uncertain refresh requires reconnect even after restart. Tests cover concurrent callers, failed keyring writes and ambiguous replies. Android callback and provider-side revocation remain separate follow-ups.

- M07b — Mail account discovery using fixed provider profiles, domain-only Thunderbird ISPDB HTTPS lookups and DNS SRV fallback, with explicit user review in the shared IMAP/SMTP forms. Existing TLS/password/OAuth transports remain authoritative. No arbitrary OIDC issuer discovery, automatic credential probes or Microsoft Autodiscover yet. The same domain discovery pattern can later be adapted for DAV consumers.

M08a: shared reader participant projection from cached From, Reply-To, To and Cc (bounded to 16 role/address pairs, no Bcc). Explicit contact lookup and creation use the existing Contacts integration; ambiguous matches require an explicit contact selection revalidated against the address. Composer recipient pickers support To, Cc and Bcc. Header addresses are not proof of identity; no automatic persistent graph relations or duplicate address book.

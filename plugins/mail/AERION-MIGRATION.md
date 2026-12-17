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
- M02 — durable incremental UID synchronization, backfill, folder checkpoints,
  deletion reconciliation and optional CONDSTORE with full fallback.
  Preserve local identities and publish knowledge-index changes transactionally.
  Reference internal/sync and internal/message.
- M03 — activation-owned scheduler, IDLE, retry/backoff and per-account status.
- M04 — bounded MIME parsing, HTML sanitization, on-demand attachments and
  CID handling. Reference internal/email and internal/sync/parse.go.
- M05 — search, message threading and remote folder operations.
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

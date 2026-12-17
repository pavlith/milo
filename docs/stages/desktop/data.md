# DS01 — Data Service Foundation

Milo introduces a host-owned, local-first data catalog in `services/data`.
It reuses the existing SQLite driver and the SDK's private WAL storage and
migration helper. No external server or new dependency is required.

- Native hosts register the service through `services/system` when a data
  directory is available. The file is `<data>/data/data.sqlite`.
- Stable IDs, owner-scoped collection names, revision and timestamps are
  persisted. Collection discovery is bounded and owner-scoped.
- This is a trusted Go API only. No plugin RPC, arbitrary SQL, or direct
  agent access is exposed. The owner is a host-supplied identity.
- Existing plugin databases and graph resource projections are unchanged.

Next: DS02 defines the dynamic schema registry and typed field metadata;
DS03 introduces transactional SQLite DDL. Keep one canonical record identity
when integrating Pages. Temphia DynDB is an architectural reference;
this stage uses Milo's existing infrastructure and contains no copied
Temphia source.

Verification: `go test ./services/data ./services/system`; desktop host
lifecycle: `go test ./desktop` in the supported native build environment.

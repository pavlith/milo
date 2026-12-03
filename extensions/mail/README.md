# Mail extension

Stage 11.1: independent portable storage foundation and shared SDK data handler.
See [Mail migration plan](../../docs/stages/extensions/mail.md).

This module is not installed or bundled by Milo yet. It has no extension
manifest, network connection or UI. The host SDK data transport now supports bounded read queries. Resource
registration and package/UI composition are the next increment. The SQLite schema is extension-private;
credentials belong to a separate platform adapter and are not stored in it.
The test fixture is synthetic and exists only inside tests.

Run from this directory:

    go mod tidy
    task test
    task check

The SQLite version and initial dependency checksums are selected from the
Petchkin donor revision documented in the migration plan. No donor source has
been imported in this increment. Dependency resolution, native Android
compilation and the Mail test suite still require verification on the project
toolchain. The Core module and Hello World API are unchanged.

The standalone backend can be built with `go build ./cmd/mail`. It uses stdin/stdout JSON-RPC and the same `backend.Handler()` intended for the bundled Android host. Queries `pavlith.mail.messages` and `pavlith.mail.message` require an active owner-scoped session and an existing folder. No fixture is seeded in production. Oversized responses fail closed; message chunking is a later increment.

From the repository root, `task mail:verify` checks and tests the independent module; `task mail:android-check` cross-compiles its backend for Android arm64. These are wired into the existing Linux and Android CI tasks. Cross-compilation is not device or bundled APK acceptance.

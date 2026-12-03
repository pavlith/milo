# Mail extension

Stage 11.1, first increment: independent portable storage foundation.
See [Mail migration plan](../../docs/stages/extensions/mail.md).

This module is not installed or bundled by Milo yet. It has no extension
manifest, network connection or UI. The host SDK data transport and resource
registration are the next increment. The SQLite schema is extension-private;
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

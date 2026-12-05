# M02 — Shared Workbench Runtime

[Roadmap](../../ROADMAP.md) · [Mobile development](../../MOBILE.md)


M02.1 extracts the registry graph into `pkgs/workbench/src/runtime/shared/runtime.ts` and
uses it from both the desktop shell and Android diagnostics. Android's
three controls now dispatch through owner-scoped actions with their original
native probe/event and theme implementations. The desktop workspace storage,
focus/keyboard management and native services remain unchanged. Unit tests
cover registry identity, editor registration before workspace restoration,
and independent shell ownership and cleanup.

This is the first M02 increment, not a mobile navigation implementation.
CI and repeat phone smoke on the new build are required before M02.1 is
accepted. The completed M01 acceptance applies to commit 5e8dfe5.


### M02.2 — Contribution and Runtime Lifecycle

M02.1 passed [Linux CI](https://github.com/pavlith/milo/actions/runs/47060116460)
and [Android CI](https://github.com/pavlith/milo/actions/runs/47060116499)
on 8949e87. Phone regression on the M02 build has not been reported.
M02.2 adds a shared terminal lifetime for both shells, removes their duplicated
teardown wiring, aborts registered actions/search providers at unmount,
and releases editor sessions without weakening normal guarded owner removal.
New regression tests cover disposal order, dirty-editor cancellation, and
in-flight action cancellation. Android pause/resume and native back
navigation remain later work. M02.2 passed [Linux CI](https://github.com/pavlith/milo/actions/runs/47062131777) and [Android CI](https://github.com/pavlith/milo/actions/runs/47062131775) on 52cc2c0. Native regression is pending.


### M02.3 — Shared Search and Navigation

Android diagnostics now include inline search for the registered diagnostic
commands and a read-only Runtime details resource. Search results dispatch
through the existing owner-validated ActionRegistry. Opening and focusing
resources uses shared editor navigation; Desktop keeps its original focus
adapter and command-center history. The details screen is rendered through the
EditorRegistry, with an explicit Back to diagnostics control. The diagnostics
pass a translation accessor to the same search contract used by Desktop.

### M02.4 — Runtime parity and verification

Both shells create isolated instances of the shared runtime. Desktop Command
Center and Android diagnostics bind search sessions to the terminal lifetime.
Terminal teardown cancels actions and search and releases editor sessions.
Normal owner removal and guarded desktop close continue to protect dirty
editors. Desktop workspace persistence keeps its version 3 format.

`task --exit-code ai:check BASE=dc94da8` passed the frontend checks and tests,
including owner-validated search, resource opening and focusing, editor close
and cancellation on teardown. Commit `18fb5f9` passed
[Linux CI](https://github.com/pavlith/milo/actions/runs/47066633276) and
[Android CI](https://github.com/pavlith/milo/actions/runs/47066632990).
Native regression remains pending. [Phone smoke](bootstrap.md#device-smoke-checklist)

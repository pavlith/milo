# M06 — System Module Mobile UI

M06 connects the Android Workbench to Settings, Logger, Notify, Task, Action
and Search. Home, Search and Settings remain the primary destinations.

## Android host

`services/system` composes the platform-independent Go graph with host-supplied
paths, logging and event dispatch. The Desktop host extends this manager
with Extensions. Both hosts use the same Workbench facades, typed events,
dependency ordering, startup rollback and scoped disposers.

In Wails `v3.2.0-nightly.20261123`, Android's `nativeInit` installs the JNI
bridge before starting Go. `application.Mobile.StoragePath()` calls
`Activity.getFilesDir()`. Milo reserves `milo/config`, `milo/data` and
`milo/cache` inside that directory. The cache location has the same lifetime
as other private files because this Wails bridge exposes the files directory.
Settings writes the existing version 1 `settings.json` under `milo/config`.
If the bridge supplies no valid private path, Milo logs the condition,
exposes read-only Settings defaults and reports storage failure through
Runtime diagnostics.

The first Wails service starts the graph before binding the Workbench
facades and before the asset-ready signal. Its shutdown hook uses a fresh
five-second budget and delegates task cancellation and disposal to the
manager. The pinned Wails Android `nativeShutdown` calls `App.Quit()`, whose
Android destroy implementation is empty. The running Go application and
graph therefore live for the process, including when a new Activity replaces
the bridge. The host guards repeated entry into the same process. Settings
writes commit immediately. Ordinary Activity destruction and process kills
cannot be used to verify graceful Wails service shutdown.

## Services and destinations

The platform adapters expose six typed native service contracts. Wails
Android routes generated binding IDs and cancel requests through the same
Go message processor as desktop. Android's binding-error envelope carries
the error as text, so the Action adapter recognizes its pinned wrapper to
preserve rejection reasons. Window-scoped events carry the same typed
payloads and revisions.

A mounted Workbench owns one projection per data service. Projections
subscribe before loading snapshots, reconcile gaps with bounded backoff and
cancel pending reads when the last subscriber leaves. Notify and Settings
stay connected for live toast delivery and theme. Tasks reconcile while
Home or Tasks is visible. Output watches records only while its screen is
mounted. Action and Search reuse owner-scoped catalog registration and
cancellable queries in the existing Workbench registries.

| Destination | Entry points and behavior |
| --- | --- |
| Settings | Bottom Navigation and registered Settings action. Search opens matching categories. The screen supports choices, booleans, individual and category resets. The Desktop editor status preference is hidden. |
| Notifications | Home and the Notifications action. Shows unread states, severity, timestamps and owner-validated actions. Read, mark all, dismiss and clear update the Go inbox. A snapshot never replays toasts. |
| Tasks | Home, Search, Tasks action and task-related notifications. Shows active and recent runs, progress, elapsed time and failure summaries. Cancelling sends the qualified ID and run number. The terminal state comes from Go. |
| Output | Settings, its contextual App Bar actions and Search. Shows structured retained logs with level, owner and text filters, expandable fields and the native clear action. |
| About Milo and Runtime diagnostics | Settings entries. Diagnostics stays a registered editor resource and uses the existing Go storage and correlated event probes. |

## Theme migration

Go Settings owns subsequent theme changes. Android reads a valid legacy
`milo.mobile.theme` value as a provisional startup preference until Go
loads. An explicit valid Go override, including System, takes precedence.
The Workbench asks Go to import the legacy choice under the Settings lock
and commit an optional `mobileThemeMigrated` marker with the same atomic
write. Successful acknowledgement allows the WebView to remove the legacy
key. The durable marker prevents a repeat import after a reset even if
WebView storage rejects removal. Failed writes leave the legacy key intact
and allow a session-only theme choice. Desktop uses its existing Go theme
preference.

## Verification

Go tests cover the six-module inventory, private Settings persistence,
rollback, cooperative task cancellation and shutdown, and retryable theme
migration. Frontend tests cover shared projection subscriptions and
cleanup, migration failure, owner-validated notification references, task
run identity, mobile destinations and native Action and Search integration.
The generated binding diff adds the Settings migration call.

`task --exit-code ai:check BASE=0f5844a` passed documentation and DX01
validation, binding discovery, Svelte diagnostics, 107 frontend tests,
Go tests and vet. Its local Android plan reported a missing Java toolchain.
`go test -race ./mobile ./desktop ./services/settings ./services/system/...`
passed. `task bindings` added only the migration method to the generated
TypeScript facade.

Chromium smoke exercised the pinned Android JavaScript transport against
a test fixture at 320×640 and 740×320. It covered theme migration,
preference changes and resets, live and suppressed toasts, inbox actions, task run cancellation,
native search routing, log filtering and clearing, diagnostics and touch
target sizes. The fixture ran in a browser with no device attached.

Both workflows passed on `8472232`. Linux produced amd64 packages. The
downloaded archive and DEB checksums verified, and the archive binary
started the Workbench and completed native X11 shutdown with both
custom and native titlebars in isolated profiles.
[Linux CI](https://github.com/pavlith/milo/actions/runs/47077558429)

Android ran `task ci:android ARCH=arm64` and produced the test-signed
arm64 APK through Wake and Bundletool. The downloaded APK checksum and
arm64 library entry verified. An earlier Android run on `aed1f50` hit
Maven Central HTTP 429 during Gradle dependency resolution.
[Android CI](https://github.com/pavlith/milo/actions/runs/47077558638) ·
[APK and checksum](https://github.com/pavlith/milo/actions/runs/47077558638/artifacts/15704524697)

Native Android runtime verification remains pending.

## Device checks

- Install the arm64 test APK on a compatible device with an isolated profile.
  Verify cold start, runtime information, the private-storage round trip
  and the correlated Go event. Repeat after backgrounding, resuming and
  recreating the Activity.
- Change theme, toast and Logger preferences, then restart. Verify Settings
  persistence and resets. Test migration from an M05 profile when the APK
  signing key allows an in-place upgrade.
- Use trusted test producers for notifications, task runs and logs. Verify
  live delivery, cancellation of the selected run, native Search results
  and Output clearing on-device.
- Check portrait and landscape, safe areas, input keyboard, screen reader
  focus, reduced motion and resource close protection.

The mobile Output screen omits clipboard copying pending device
verification. Notifications are in-app. Extensions, OS notification
delivery, push and background sync remain future work.

# M05 — Mobile Workbench & Navigation

The Android bootstrap lazily loads `workbench/mobile/shell.svelte`. The
shell owns its Android adapter and one shared Workbench runtime. It mounts
an App Bar, scrollable Screen and registry-driven Bottom Navigation.
Android starts the isolated Go diagnostic service. The shell's English
dictionary entries use the existing locale fallback. [Design system](design-system.md) · [Platform adapters](../../ARCHITECTURE.md#frontend-platform-adapters)

## Destinations and Back

| Destination | Registration | Presentation |
| --- | --- | --- |
| Primary | `mobileDestination` with `placement: "primary"` | Home, Search and Settings appear in the Bottom Navigation. Selecting a primary destination starts its history from Home. |
| Nested screen | `mobileDestination` with `placement: "screen"` | About Milo opens from an action or a screen link. The App Bar shows Back and the title. |
| Resource | Existing `editor` registration and optional choices | A single full-screen renderer uses the shared Editor Registry, Editor Manager and editor context. Runtime diagnostics is a singleton resource. |

A route stores a screen registration ID or an editor instance ID. The
shared open and focus actions resolve an editor choice or existing
instance. Opening an already registered instance raises it in the stack.
The renderer loads on demand and uses the shared unavailable and retry
states. EditorManager retains ownership of sessions, dirty state and
disposal. Removing contributions through their owner prunes their routes.

Back dismisses the active close dialog or action sheet, then returns from
a nested destination or resource. Returning from a resource calls
`EditorManager.close` and keeps the resource visible if the user
cancels or a save or discard fails. A successful close restores the
previous destination. Back at Home yields to the host. The stack is kept
in memory and does not create WebView history entries.

The Android adapter exposes `platform.navigation.nativeBack = null`.
The pinned Wails `v3.2.0-nightly.20261123` handles Android Back by calling
WebView history when available and falling through to Activity behavior.
The pin provides no public callback to intercept Back for this shell.
Use the App Bar Back control to navigate and to invoke the dirty-editor
guard on Android. System Back follows the host and cannot run that guard.
[Wails Android Activity at the pinned release](https://github.com/wailsapp/wails/blob/v3.2.0-nightly.20261123/v3/internal/commands/build_assets/android/app/src/main/java/com/wails/app/MainActivity.java#L938-L945)

## Contributions and search

Register mobile contributions from trusted Android-compatible setup code
using the existing Contribution Registry and owner lifecycle. A
`mobileDestination` has a namespaced ID, translated title, optional icon
and order, placement and a component or lazy loader. A `headerAction`
with `mobileDestination` targeting a screen ID or editor type ID appears
in the contextual action sheet. It dispatches the action with the
contribution's owner. Expose a nested destination in Search by registering
a listed action that opens it. Editor choices appear in Home and Search.
Android activates its own built-in contributions and shared search and
navigation actions. Desktop-only registrations stay in Desktop.

Search uses the shared action and editor providers, ranking and result
ownership. The screen presents provider groups as they finish and shows
loading, empty and provider error states. Query changes and leaving Search
cancel pending provider work. Returning to Search retains the query and
runs it against the live registry. Result actions use the provider owner,
including shared editor opening and focusing.

## Preferences and diagnostics

Settings applies System, Light or Dark through the Android theme adapter.
The Workbench stores the validated mode under `milo.mobile.theme` through
`PreferenceStorage`. It defaults to System for an absent or invalid value.
Storage failure leaves the theme usable for the session and surfaces a
message in Settings. Version uses the native probe value when available
and the version from the bundled frontend otherwise.

The runtime probe starts when the shell mounts and its status appears on
Home. Open Runtime diagnostics from Home, Settings or Search to view the
Go connection, version, OS, architecture, private-storage result and
correlated event test. The tests dispatch owner-scoped actions and retain
adapter cancellation and timeouts. Shell teardown releases its searches,
actions, editor sessions, platform and subscriptions.

## Verification

- `task --exit-code ai:check BASE=624d3ed` passed. Six focused frontend tests
  cover destination registration and removal, Back ordering, resource
  opening and focus, dirty-close rejection, search cancellation and action
  ownership, theme persistence and storage failure, and runtime disposal.
- Simulated Android rendering in Chrome at 320 × 640, 390 × 844 and 740 ×
  320 CSS pixels exercised the production frontend against a stubbed native
  bridge. The smoke covered the navigation, search, settings and diagnostic
  flows, touch target heights, horizontal overflow, a reduced-height Search
  viewport and all three theme modes.
- Quick builds passed on `ccee01a`. Android CI built the Wake AAB, converted
  it with Bundletool and verified the test-signed arm64 APK. The downloaded
  APK matched its published SHA-256. [Linux CI](https://github.com/pavlith/milo/actions/runs/47072178253) · [Android CI](https://github.com/pavlith/milo/actions/runs/47072178318) · [APK and checksum](https://github.com/pavlith/milo/actions/runs/47072178318/artifacts/15702676859)
- The Linux archive matched its published SHA-256. Under X11 with isolated
  profiles, the packaged Workbench reached readiness and shut down on native
  close with both titlebar modes. Wayland, native dirty-editor quit and
  workspace restoration still require native regression checks.
- Physical Android smoke is pending. ADB was unavailable on the development
  host. Exercise startup, probe and private storage, the correlated event,
  Settings theme persistence after relaunch, and Search-to-resource Back on
  the test-signed APK. Check the keyboard and safe-area behavior in both
  orientations on the device.

System module mobile UI and Android extension execution remain in M06 and
M07. The Android package retains its experimental test-signing distribution
policy. [Android build and device workflow](../../MOBILE.md)

# M03 — Platform Abstraction Layer

[Roadmap](../../ROADMAP.md) · [Architecture](../../ARCHITECTURE.md#frontend-platform-adapters) · [Mobile development](../../MOBILE.md)

The bootstrap selects the shell from Wails platform metadata, with the
callable Android bridge as a fallback. It lazily loads the shell and creates
its platform adapter. The shell receives the adapter as a typed prop. Desktop
provides it to trusted descendants through Svelte context. Both shells build
their own Workbench runtime and attach adapter disposal to the terminal
Workbench lifetime.

| Capability | Desktop | Android |
| --- | --- | --- |
| Application lifecycle controls | Workbench readiness, guarded close and quit | Unavailable |
| Native window | Minimize, maximize/restore, close and window state events. Custom titlebar follows the host flag. | Unavailable |
| Native services | Generated bindings and typed events for trusted system modules | Diagnostic probe and correlated event round trip |
| Frontend preferences | WebKit profile with existing keys and workspace version 3 | WebView profile available through the same contract |
| Theme | Go Settings supplies System, Light or Dark | Starts with the system preference. The diagnostic switch applies a session override. |
| Native Back | Unavailable | Unavailable. Runtime details provides an in-app Back control. |

Desktop service facades keep Wails imports and native subscriptions at the
platform boundary. Each consumer uses its existing visibility or shell
lifetime. Go Settings remains the durable desktop preference store.
Frontend preference readers use their existing defaults when the profile
is unavailable. Workspace persistence can retry a failed write.

The Android adapter validates the version, OS, architecture and private
storage result at the diagnostic boundary. It subscribes before sending the
event request, matches a per-request nonce, and clears the subscription on
completion, failure, timeout or cancellation. The two Android-only binding
calls use the pinned Wails runtime's `Call.ByName` and cancellable promises.
The desktop bindings and Go host contracts are unchanged.

## Acceptance checks

- Both shells use isolated adapters and the shared runtime. Platform detection
  uses Wails metadata and the Android bridge.
- Guarded native desktop close still waits for the editor manager and flushes
  workspace metadata before approval. Normal owner deactivation protects dirty
  editors. Terminal teardown releases subscriptions, actions and editor sessions.
- Desktop workspace metadata, pane geometry and preference keys remain
  compatible. Android Runtime details and diagnostic actions remain reachable
  through shared search.
- Linux packaging and the Wake AAB → Bundletool → arm64 APK flow are verified
  by their respective CI jobs.

## Verification

`task --exit-code ai:check BASE=dc94da8 MODE=full` passed the host, frontend,
SDK, Linux desktop resource, and Hello World checks. The frontend regression
suite covers platform selection, unavailable
capabilities, independent adapter lifetimes, preference access failure and
workspace retry, System/Light/Dark themes, native close and maximize
subscriptions, and Android probe/event cancellation and timeouts.

The [Linux CI](https://github.com/pavlith/milo/actions/runs/47067694676) build on
`929061a` passed. The archive checksum verified locally, and the packaged
binary reached Workbench readiness and shut down on native window close under
X11 with both titlebar modes in isolated profiles.

[Android CI](https://github.com/pavlith/milo/actions/runs/47067694716) passed on
`929061a` after a retry for an HTTP 429 from Maven Central. Wake produced the
AAB, and Bundletool produced the verified test-signed arm64 APK.
[APK and checksum](https://github.com/pavlith/milo/actions/runs/47067694716/artifacts/15700651949)

Wayland, native dirty-editor quit and workspace restoration regressions remain
pending. Physical Android smoke is pending. On a device, repeat the
[M01 checklist](bootstrap.md#device-smoke-checklist) and use search to open
Runtime details and return to diagnostics.

M05 owns the native Back integration and mobile navigation. Pause/resume,
native insets, file selection, share intents, permissions and notifications
are future Android integration work. The diagnostic shell continues to run
the isolated Android host.

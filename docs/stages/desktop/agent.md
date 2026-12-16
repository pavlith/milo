# Desktop AI assistant — AI01 / AI02 / AI03 / AI04

## Scope

AI01 adds an optional trusted AI Assistant view in the Secondary Sidebar, with a Header action and Command Center action. AI01 initially offered Chat and Agent; AI03 adds Ask and Plan as described below. Each workspace search or action requires an explicit user click. The first domain mutation is My Tasks' insert-only Create task tool. This is the initial VS Code-style interaction, not unrestricted computer control.

## AI02 — shared AI Elements

The UI package adopts shadcn-svelte's MIT Message, Bubble and Trace primitives from revision `78a393c93e3cdff2c8ea3a3b0d243092031c09e0`, using Milo utility imports, palette and density. Chat, PromptInput, Confirmation and ToolTrace are compositions adapted from the upstream AI Elements patterns. PromptInput uses the existing Milo Input Group with the upstream textarea adapter, moves mode selection to the composer and supports Enter to send / Shift+Enter for a newline (IME-safe). Chat retains scroll position when the user reads older messages and provides a jump-to-latest button. ToolTrace groups approved/rejected/completed operations and exact arguments with their result in a collapsible row. Pending approval remains a separate visible card.

The full upstream Message Scroller requires an additional primitive package, so AI02 uses a local native-scroll adaptation, not the upstream scroller implementation. At AI02 the model transport, approval callbacks, plain-text rendering and in-memory history were unchanged. AI03 adds Ask/Plan/Agent. AI04 adds streaming. Markdown, provider selector and attachments remain later increments. No new runtime dependencies or lockfile changes. Upstream license: `pkgs/ui/licenses/shadcn-svelte-ai.md`. Reference: https://shadcn-svelte.com/docs/ai-elements.

## AI03 — Ask / Plan / Agent

- Ask answers questions and can request approved read-only workspace searches; it cannot navigate or invoke actions. Plan has the same search capability and additionally publishes a structured proposal of one to eight steps. It can see the available action catalog for planning, but cannot execute it. Agent can request search, open a registered result and invoke explicitly delegated actions.
- The Go transport validates the mode, exposes only the matching tools, rejects out-of-mode model calls (including unlisted action IDs) and checks tool history in the current turn. The Workbench checks the mode again when constructing a proposal and when approving it. Existing live registry and plugin authorization remain the actual execution boundary; the transport does not execute tools and is not a standalone permissions service.
- The Plan card follows the upstream Trace composition. All steps are proposed, never marked completed by the model. Publishing is a local presentation operation and terminates that turn; it has no workspace effect. "Prepare in Agent" changes mode and fills an editable draft, without sending it or executing anything. Sending the draft starts a new turn, and every search or action still requires confirmation. Previous plans and tool results stay in the in-memory conversation.
- Go and frontend tests cover mode allowlists, malformed plan payloads, current-turn restrictions and action proposals. The UI contract test checks the draft-only handoff. No new dependencies or binding signature changes. Provider integration and UI acceptance remain pending.

## AI04 — streaming through Wails

The Go provider uses OpenAI-compatible SSE chat completions. It accumulates visible assistant text and exposes bounded cumulative snapshots through the existing trusted Wails IPC boundary. The frontend polls every 100 ms while Complete is in flight, with one poll outstanding; missed snapshots do not lose text. The final validated completion remains authoritative. No Node server, event broadcast or new dependencies are required. Providers that return a normal JSON completion are supported; set `MILO_AI_STREAM=off` before launch for providers that reject streaming. Requests are never automatically repeated.

Only completed SSE responses with an accepted finish reason and DONE marker can produce a tool proposal. Tool argument fragments and provider reasoning are not sent as snapshots. Existing Go mode policy, action catalog validation and explicit confirmations still apply. The native stream table is bounded, keyed by random per-request IDs, and cleared when Complete returns or is cancelled. Stop cancels the HTTP request and suppresses late snapshots. Interrupted text is labeled and retained locally for review but is excluded from subsequent model history. The transcript follows the live edge unless the user scrolls away.

Go tests cover SSE parsing, fragmented tool arguments, interruption, cancellation and JSON compatibility. Frontend tests cover cumulative snapshots and stale/cancelled polls. Generated Wails binding verification and native streaming acceptance are pending.

## AI05 — ChatGPT plan provider (initial Linux implementation)

The shared AI Providers settings page and assistant selector default to the ChatGPT subscription option, with the existing environment-configured OpenAI-compatible API as an explicitly selected alternative. The official open-source dynamic registration flow uses system browser sign-in, an IPv4 loopback callback, one-time state and nonce, PKCE S256, the issued client ID, stable host UUID, ID-token RS256/JWKS validation and the granted direct-plan scopes. Separate account registrations are stored atomically under Milo's native config directory in a 0700 directory and 0600 file. No OAuth credentials are returned through Wails or exposed to plugin processes by this feature. Refresh and credential writes are serialized with a Linux file lock across Milo processes. Local sign-out attempts renewable-session revocation and preserves the registration; a failed remote revocation is reported.

Models are loaded from the selected account's public model catalog. Subscription inference uses the public /v1/responses endpoint with store=false and stream=true, namespaced Milo functions, and the same final tool validation and explicit approval workflow as the API provider. No private ChatGPT endpoints, Codex credentials or automatic API-billing fallback. The account/model/provider is pinned to each chat; changing it requires a new chat. Eligible requests share the user's existing plan limits. See https://developers.openai.com/siwc/token-sharing-open-source and https://chatgpt.com/settings/usage.

This is a preview implementation for a single running Linux desktop instance. Live OAuth consent, model discovery, multi-turn function calling, binding regeneration, sign-in branding and native UI acceptance still require verification. The local credential file is permission-protected, not an OS keyring. The current conversation adapter does not yet retain encrypted reasoning items; some reasoning-model multi-turn tool calls may need further work. Anthropic, Gemini and GUI configuration of arbitrary API endpoints remain later work.

## Configure and run

Set environment variables in the process that starts Milo. The service is inert when not configured. Examples (replace the model and key with your own provider configuration):

```sh
export MILO_AI_MODEL='your-model'
export MILO_AI_API_KEY='your-provider-key'
# Optional; default is https://api.openai.com/v1
export MILO_AI_BASE_URL='https://your-provider.example/v1'
task dev:x11
```

For a compatible local model server, set MILO_AI_BASE_URL to e.g. http://127.0.0.1:11434/v1 and MILO_AI_MODEL to a model available on that server; a loopback endpoint can omit the key. Chat completions and, for Agent mode, function tool calling must be supported. The provider must accept the request's max_tokens parameter and parallel_tool_calls=false; streaming uses stream=true by default. Credentials remain in the native process and are never included in the Workbench response, settings or log history. The Linux plugin launcher removes MILO_AI_* from its inherited environment; this is not a full sandbox against a malicious same-user process. Configure the provider outside the app for this increment.

## Execution and trust

- The desktop Wails service performs bounded, cancellable HTTP requests to the configured HTTPS or loopback endpoint, without redirect following. It has no execution tools, filesystem access methods or privileged plugin routes. Chat history and the local operation audit stay in the mounted Workbench view for the session; they are not persisted.
- The model sees only the conversation and the explicitly delegated action catalog. Tool calls are proposals, not commands. The Workbench validates arguments, displays the action ID and exact arguments, and rechecks the live Action Registry when the user approves. Search approval explicitly covers sending up to 12 result titles and opaque handles to the configured provider, never full records or file contents. A result action uses the exact locally stored reference and owner, not a model-provided resource or arguments.
- Plugin backend actions opt in with `agentTool`, a bounded description of the argument contract. The plugin host delegates these actions to the reserved `milo.agent` owner; wildcard delegates alone are not tools. Existing plugin authorization and domain validation remain in force. My Tasks exposes a new insert-only action with title, optional notes, due date and priority; the backend chooses a fresh ID and default status. It cannot update or delete existing tasks.
- Stop cancels the in-flight provider or tool request. A previously approved operation may already have committed; an interrupted action is not automatically retried. The conversation is bounded to 64 messages, the request to 128 KiB, and each user turn to six tool steps. Untrusted results and tool metadata are data; the model cannot bypass confirmation, invent a result handle, use a shell, or access the raw Wails bridge.
- Linux Desktop is the active target; Android UI is unchanged.

## Acceptance and follow-up

Go transport tests cover endpoint validation, chat/agent routing and invalid histories. Frontend contract tests cover explicit delegation, proposal-only execution, stale actions, and bounded search projections. My Tasks tests cover insert-only behavior and invalid arguments. Run `task go:test`, `task frontend:check`, `task frontend:test`, `task bindings`, and the Task plugin verification path, then verify the desktop UI with a configured model in both modes. Actual build, generated binding drift check, provider and native UI acceptance are pending.

Next increments: Markdown, model selector, persistent opt-in conversation history, model settings and OS keyring integration, previewable mail drafts, typed plugin tool schemas and scoped capabilities, task-based long-running agent runs with cancellation, and undo/transaction support where the domain permits it. Do not expose arbitrary shell commands or unrestricted mutation tools.

## LC10f.5 — approved resource context tool

Ask, Plan and Agent may propose get_resource_context with exactly one opaque
current-turn search handle marked canContext. The trusted Workbench resolves
owner-bound canonical addresses from its existing search session and displays
the exact additional eligible identities (at most twelve total) for approval.
No model-provided URI, depth, scope or content permission is accepted.
Handles do not repeat across turns in a mounted session; stale provider
registrations or a reset invalidate pending context proposals.

After approval, the next existing Complete call carries an out-of-band
approval descriptor, not a model argument. The Go transport validates the
paired tool call, approval marker, current-turn search handles and owners.
It creates a single-use metadata policy for exactly those resources, traverses
and assembles through Knowledge Service (depth 2, at most 12 nodes, 24 edges,
6000 JSON bytes and 2048 estimated tokens). The local user's provider
authorization remains mandatory. The raw graph replaces the approval marker
only in the native copy of that outbound request, under the grant context.
The provider/account/model is pinned by the existing conversation controls.
Subsequent requests carry only the local approval marker, not raw graph
data; assistant replies may naturally contain disclosed information and
remain in history. This does not revoke data already received by a provider.
No new Wails RPC, plugin capability, content grant or database change.
The native bridge remains trusted, not a security sandbox against a
compromised Workbench. A failed retrieval fails the completion; detailed
local context inspection and citations are deferred to LC10f.6.

## LC10f.6 — local context receipts and source citations

For a successful context-bearing model completion the native bridge returns
a separate receipt derived from the exact assembled outbound graph, not
from model output. Ordinary completions retain their existing wire shape.
The receipt carries the paired call ID, exact JSON and byte/token counts.
The trusted frontend validates it against the approved scope, graph
contract, and fixed integration limits, then stores it separately from
messages in the in-memory chat view. No receipt is included in subsequent
model requests. Failed or cancelled completions do not establish a receipt;
this is not evidence that no data reached a remote provider.

Context Inspector shows the delivered resource titles, canonical identities,
revisions, directed relations, size and incompleteness flags. It is a
historical disclosure record, not proof the model relied on any source.
ResourceLink and the existing trusted live navigation routes open resources
or the current local graph only on user action. The live graph may differ
from the delivered snapshot. The model is instructed to cite exact canonical
URI markers [[source:milo://owner/type/id]]. The renderer converts only
markers matched to receipts from the same user turn into numbered buttons;
unknown markers remain inert text. Citations are provenance links, not
verification of factual claims. New chat clears the local receipts.
No new RPC, persistence, content grants or dependencies.


## LC11 — knowledge-assisted completions

All three modes use `search_workspace`, `get_resource_context` and
`get_resource_content`. The user chooses whether to send verified relations
and confirms content separately. Search titles are live Knowledge metadata.
An explicit local review can add selected content-match titles, with exact
revision checks before sharing. The model supplies the query or opaque handle.
The Workbench supplies the exact scope, chosen permissions and recipient.

The existing native completion bridges hold a single-use approval for at
most one minute and revalidate the provider and source revisions before
constructing the outbound payload. OpenAI-compatible and subscription
transports carry the same context semantics. The model receives excerpts as
untrusted tool data and is instructed to cite exact fragment addresses. The
local Context Inspector retains the sent data separately from the messages.
Cancellation invalidates active access. A provider may retain data that it
already received.

See [LC11 Knowledge](knowledge.md#lc11--approved-semantic-content-retrieval)
for provider coverage, retrieval limits, and verification.

## LC12g — historical source explorer

The existing Context Inspector groups exact sent passages under their
canonical resources and displays the sent revision, heading, position,
partial flags, admission order, graph depth and directed edges. Admission
order is not a BM25 score. Actual bytes, estimated tokens, provider calls,
content reads, elapsed retrieval time and graph usage are shown against
native limits. EN/RU approval copy reflects the four-resource/eight-passage
budget and the per-resource byte cap.

Fragment citations focus the exact historical passage in its originating
receipt; metadata citations retain normal resource navigation. A repeated
fragment marker with conflicting delivered text or revision is inert for
that turn. Historical excerpts remain text, not markup. Current resource
links reuse the existing navigation route; a document passage uses an exact
block anchor only if the receipt contains a matching same-revision contains
edge, otherwise it opens the document. The current graph remains separate
from the historical snapshot. No new RPC, storage or dependency.

Regression tests cover grouping, citation provenance, conflicting markers,
turn isolation and conservative block navigation. Linux CI and interactive
acceptance are pending.


## LC13 — limits and citation targets

Knowledge owns the retrieval, byte, estimated token, graph, fragment, provider
call and deadline limits. Go checks the numbers used by the Workbench and SDK
validators. The approval dialog uses those Workbench limits in both languages.

A citation points to a disclosed resource or an exact fragment in a specific
local receipt. Reusing the same fragment marker for different delivered
revisions or text leaves the marker inert. Later metadata leaves the earlier
fragment receipt available. Resource and fragment details come from the
receipt, and the current source opens through its owner. [Release consolidation](lc13.md)


## AI Audio — bounded speech transport

The desktop registers a separate `services/audio` Wails service. Its two optional capabilities are recorded speech transcription (editable text only) and explicit text synthesis (MP3). Audio never invokes agent tools or submits chat prompts. No recordings or speech files are persisted by this service.

Configure independently of the text provider:
- `MILO_AUDIO_BASE_URL`: OpenAI-compatible base URL (default https://api.openai.com/v1).
- `MILO_AUDIO_API_KEY`: required for non-loopback hosts; never reuse ChatGPT account tokens.
- `MILO_AUDIO_TRANSCRIPTION_MODEL`: explicitly opt in to transcription (for OpenAI, gpt-transcribe).
- `MILO_AUDIO_SPEECH_MODEL` and `MILO_AUDIO_VOICE`: opt in to a provider-supported /audio/speech model and voice. No deprecated OpenAI TTS model is selected by default.

The service enforces HTTPS except loopback HTTP, no redirects, bounded requests/responses, cancellation and at most two concurrent requests. It does not silently switch providers. Live microphone capture, playback, device settings, native WebView permission handling and realtime voice sessions are separate UI/transport work; the current RPC supports completed recordings only. An API account is separate from ChatGPT subscription usage.


### AU02 — microphone dictation

A reusable browser recording adapter uses MediaRecorder with feature-detected audio formats. The microphone is requested only after an explicit click. Finish requests transcription using the configured audio provider; cancel, device loss, a 60-second timeout or an 8 MiB limit discard the local recording instead. Tracks are released on completion, cancellation, failure and late permission grants. The resulting text is appended to the editable draft, preserving existing text and the 4000-character composer limit. Sending the draft remains a separate action. Switching chats or unmounting cancels dictation. Unsupported WebViews and unconfigured transcription disable the microphone control. Native microphone permission behavior must be verified on each desktop target. No realtime voice or automatic playback is included.


### AU03 — explicit speech playback

Completed assistant text replies can be read aloud through the separately configured audio provider. The explicit read-aloud button describes the text transfer. Tool calls, approval cards, raw context receipts and citation addresses are not submitted for speech synthesis. The UI shares a reusable AudioPlayer with play/pause, seeking, elapsed time and stop. A single speech session owns a bounded MP3 blob URL; cancellation, starting another reply, sending a new message, changing chats, starting dictation and unmounting release the current session. Playback attempts to start after synthesis, with manual Play available if WebView autoplay policy blocks it. No audio is persisted, and there is no automatic synthesis of new messages. The capability is hidden if no speech provider or MP3 playback is available. Tests cover citation filtering, response bounds, stale requests and URL cleanup; native playback and the full desktop build still require verification.

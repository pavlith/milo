# Desktop AI assistant — AI01 / AI02

## Scope

AI01 adds an optional trusted AI Assistant view in the Secondary Sidebar, with a Header action and Command Center action. Chat mode answers questions without tools; Agent mode can request workspace search, open a registered result or invoke an explicitly delegated action. Each tool step requires an explicit user click. The first domain mutation is My Tasks' insert-only Create task tool. This is the initial VS Code-style interaction, not unrestricted computer control.

## AI02 — shared AI Elements

The UI package adopts shadcn-svelte's MIT Message, Bubble and Trace primitives from revision `78a393c93e3cdff2c8ea3a3b0d243092031c09e0`, using Milo utility imports, palette and density. Chat, PromptInput, Confirmation and ToolTrace are compositions adapted from the upstream AI Elements patterns. PromptInput uses the existing Milo Input Group with the upstream textarea adapter, moves mode selection to the composer and supports Enter to send / Shift+Enter for a newline (IME-safe). Chat retains scroll position when the user reads older messages and provides a jump-to-latest button. ToolTrace groups approved/rejected/completed operations and exact arguments with their result in a collapsible row. Pending approval remains a separate visible card.

The full upstream Message Scroller requires an additional primitive package, so AI02 uses a local native-scroll adaptation, not the upstream scroller implementation. The model transport, tool approval callbacks, plain-text rendering, in-memory history and Chat/Agent semantics remain unchanged. Markdown, streaming, provider selector, attachments and Ask/Plan/Agent are later increments. No new runtime dependencies or lockfile changes. Upstream license: `pkgs/ui/licenses/shadcn-svelte-ai.md`. Reference: https://shadcn-svelte.com/docs/ai-elements.

## Configure and run

Set environment variables in the process that starts Milo. The service is inert when not configured. Examples (replace the model and key with your own provider configuration):

```sh
export MILO_AI_MODEL='your-model'
export MILO_AI_API_KEY='your-provider-key'
# Optional; default is https://api.openai.com/v1
export MILO_AI_BASE_URL='https://your-provider.example/v1'
task dev:x11
```

For a compatible local model server, set MILO_AI_BASE_URL to e.g. http://127.0.0.1:11434/v1 and MILO_AI_MODEL to a model available on that server; a loopback endpoint can omit the key. Chat completions and, for Agent mode, function tool calling must be supported. The provider must accept the request's max_tokens parameter and, in Agent mode, parallel_tool_calls=false. Credentials remain in the native process and are never included in the Workbench response, settings or log history. The Linux plugin launcher removes MILO_AI_* from its inherited environment; this is not a full sandbox against a malicious same-user process. Configure the provider outside the app for this increment.

## Execution and trust

- The desktop Wails service performs bounded, cancellable HTTP requests to the configured HTTPS or loopback endpoint, without redirect following. It has no execution tools, filesystem access methods or privileged plugin routes. Chat history and the local operation audit stay in the mounted Workbench view for the session; they are not persisted.
- The model sees only the conversation and the explicitly delegated action catalog. Tool calls are proposals, not commands. The Workbench validates arguments, displays the action ID and exact arguments, and rechecks the live Action Registry when the user approves. Search approval explicitly covers sending up to 12 result titles and opaque handles to the configured provider, never full records or file contents. A result action uses the exact locally stored reference and owner, not a model-provided resource or arguments.
- Plugin backend actions opt in with `agentTool`, a bounded description of the argument contract. The plugin host delegates these actions to the reserved `milo.agent` owner; wildcard delegates alone are not tools. Existing plugin authorization and domain validation remain in force. My Tasks exposes a new insert-only action with title, optional notes, due date and priority; the backend chooses a fresh ID and default status. It cannot update or delete existing tasks.
- Stop cancels the in-flight provider or tool request. A previously approved operation may already have committed; an interrupted action is not automatically retried. The conversation is bounded to 64 messages, the request to 128 KiB, and each user turn to six tool steps. Untrusted results and tool metadata are data; the model cannot bypass confirmation, invent a result handle, use a shell, or access the raw Wails bridge.
- Linux Desktop is the active target; Android UI is unchanged.

## Acceptance and follow-up

Go transport tests cover endpoint validation, chat/agent routing and invalid histories. Frontend contract tests cover explicit delegation, proposal-only execution, stale actions, and bounded search projections. My Tasks tests cover insert-only behavior and invalid arguments. Run `task go:test`, `task frontend:check`, `task frontend:test`, `task bindings`, and the Task plugin verification path, then verify the desktop UI with a configured model in both modes. Actual build, generated binding drift check, provider and native UI acceptance are pending.

Next increments: streaming responses, persistent opt-in conversation history, model settings and OS keyring integration, previewable mail drafts, typed plugin tool schemas and scoped capabilities, task-based long-running agent runs with cancellation, and undo/transaction support where the domain permits it. Do not expose arbitrary shell commands or unrestricted mutation tools.

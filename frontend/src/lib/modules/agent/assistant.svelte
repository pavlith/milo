<script lang="ts">
    import { onMount, onDestroy, tick } from "svelte";
    import { Bot, Plus, Send, Square } from "@lucide/svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Select } from "@milo-platform/ui/select";
    import { PanelFeedback } from "@milo-platform/ui/panel";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { agentAPI } from "$lib/platform/desktop/agent";
    import { language, t } from "$lib/i18n";
    import { useAgentRegistry } from "./contributions";
    import { availableActions, createToolSession, type Proposal, type ToolResult } from "./tools";
    import { maxMessages, maxToolSteps, toolResult, type Message, type ToolCall } from "./protocol";

    const registry = useAgentRegistry();
    const tools = createToolSession(registry.actions, registry.searches);
    let configured = $state<boolean>();
    let mode = $state<"chat" | "agent">("chat");
    let prompt = $state("");
    let messages = $state.raw<Message[]>([]);
    let audit = $state.raw<Record<number, { title: string; detail: string }>>({});
    let outcomes = $state.raw<Record<number, ToolResult>>({});
    let active = $state(false);
    let busy = $state(false);
    let pending = $state.raw<{ call: ToolCall; proposal: Proposal }>();
    let feedback = $state("");
    let failure = $state("");
    let list = $state<HTMLDivElement>();
    let controller: AbortController | undefined;
    let steps = 0;
    let disposed = false;

    onMount(() => {
        void agentAPI.configured().then((value) => { if (!disposed) configured = value; }).catch(() => {
            if (!disposed) { configured = false; failure = "agent.configureFailed"; }
        });
    });
    onDestroy(() => {
        disposed = true;
        controller?.abort();
        controller = undefined;
    });

    function append(message: Message) {
        messages = [...messages, message];
        void tick().then(() => { if (list) list.scrollTop = list.scrollHeight; });
    }

    function appendResult(call: ToolCall, result: ToolResult) {
        outcomes = { ...outcomes, [messages.length]: result };
        append(toolResult(call, result));
    }

    function resultLabel(result: ToolResult) {
        switch (result.status) {
            case "searched": return $t("agent.searchDone");
            case "completed": return $t("agent.success");
            case "rejected_by_user": return $t("agent.rejected");
            case "step_limit": return $t("agent.limit");
            case "cancelled_effect_not_confirmed": return $t("agent.stopped");
            case "unavailable": return $t("agent.unavailable");
            default: return $t("agent.actionFailed");
        }
    }

    function finish() {
        controller = undefined;
        active = false;
        busy = false;
        pending = undefined;
    }

    async function advance(run: AbortController) {
        if (messages.length >= maxMessages - 1) {
            failure = "agent.historyLimit";
            finish();
            return;
        }
        busy = true;
        try {
            const reply = await agentAPI.complete({
                messages,
                agent: mode === "agent",
                actions: mode === "agent" ? availableActions(registry.actions, $t) : [],
            }, run.signal);
            if (controller !== run) return;
            append(reply);
            const call = reply.tool_calls?.[0];
            if (!call) { finish(); return; }
            if (++steps > maxToolSteps) {
                appendResult(call, { ok: false, status: "step_limit" });
                feedback = "agent.limit";
                finish();
                return;
            }
            let proposal: Proposal | undefined;
            try {
                proposal = mode === "agent" ? tools.proposal(call, $t, $language) : undefined;
            } catch {
                // A stale or invalid registered action is not an executable proposal.
            }
            if (!proposal) {
                appendResult(call, { ok: false, status: "unavailable" });
                failure = "agent.unavailable";
                finish();
                return;
            }
            audit = { ...audit, [messages.length - 1]: { title: proposal.title, detail: proposal.detail } };
            pending = { call, proposal };
            busy = false;
            void tick().then(() => { if (list) list.scrollTop = list.scrollHeight; });
        } catch {
            if (controller !== run) return;
            failure = "agent.failed";
            finish();
        }
    }

    function submit() {
        const value = prompt.trim();
        if (!configured || active || !value) return;
        if (messages.length >= maxMessages - 2) { failure = "agent.historyLimit"; return; }
        failure = "";
        feedback = "";
        prompt = "";
        steps = 0;
        tools.reset();
        const run = new AbortController();
        controller = run;
        active = true;
        append({ role: "user", content: value });
        void advance(run);
    }

    async function approve() {
        const proposal = pending;
        const run = controller;
        if (!proposal || !run || busy || mode !== "agent") return;
        busy = true;
        failure = "";
        try {
            const result = await proposal.proposal.run(run.signal);
            if (controller !== run) return;
            pending = undefined;
            appendResult(proposal.call, result);
            if (!result.ok) {
                failure = "agent.actionFailed";
                finish();
                return;
            }
            feedback = proposal.proposal.kind === "search" ? "agent.searchDone" : "agent.success";
            await advance(run);
        } catch {
            if (controller !== run) return;
            pending = undefined;
            appendResult(proposal.call, { ok: false, status: "not_confirmed" });
            failure = "agent.actionFailed";
            finish();
        }
    }

    function reject() {
        if (!pending || busy) return;
        appendResult(pending.call, { ok: false, status: "rejected_by_user" });
        feedback = "agent.rejected";
        finish();
    }

    function stop() {
        if (!active) return;
        controller?.abort();
        if (pending) appendResult(pending.call, { ok: false, status: "cancelled_effect_not_confirmed" });
        feedback = "agent.stopped";
        finish();
    }

    function newChat() {
        if (active) return;
        messages = [];
        audit = {};
        outcomes = {};
        tools.reset();
        failure = "";
        feedback = "";
        prompt = "";
    }
</script>

<div class="agent-view">
    <Toolbar class="agent-toolbar" aria-label={$t("agent.mode")}>
        <Select bind:value={mode} aria-label={$t("agent.mode")} disabled={active} class="min-w-0 flex-1 text-xs">
            <option value="chat">{$t("agent.chat")}</option>
            <option value="agent">{$t("agent.agent")}</option>
        </Select>
        <Button size="icon-xs" variant="ghost" title={$t("agent.new")} aria-label={$t("agent.new")} disabled={active} onclick={newChat}>
            <Plus aria-hidden="true" />
        </Button>
        {#if active}
            <Button size="icon-xs" variant="ghost" title={$t("agent.stop")} aria-label={$t("agent.stop")} onclick={stop}>
                <Square aria-hidden="true" />
            </Button>
        {/if}
    </Toolbar>

    <div bind:this={list} class="transcript scrollbar-thin" role="log" aria-label={$t("agent.title")}>
        <p class="notice">{$t("agent.privacy")}</p>
        {#if configured === undefined}
            <PanelFeedback kind="loading" message={$t("agent.connecting")} />
        {:else if !configured}
            <PanelFeedback kind="empty" message={$t("agent.unconfigured")} />
        {:else if !messages.length}
            <div class="welcome">
                <Bot aria-hidden="true" />
                <p>{$t("agent.welcome")}</p>
            </div>
        {/if}
        {#each messages as message, index (index)}
            {#if message.role !== "tool" && message.content}
                <article class="message" data-role={message.role}>
                    <h3>{$t(message.role === "user" ? "agent.you" : "agent.assistant")}</h3>
                    <p>{message.content}</p>
                </article>
            {/if}
            {#if audit[index] && message.tool_calls?.[0] !== pending?.call}
                <article class="message trace">
                    <h3>{$t("agent.requestedTool")}</h3>
                    <p>{audit[index].title}</p>
                    <pre>{audit[index].detail}</pre>
                </article>
            {/if}
            {#if message.role === "tool" && outcomes[index]}
                {@const outcome = outcomes[index]}
                <article class="message" data-role="tool">
                    <h3>{$t("agent.tool")}</h3>
                    <p>{resultLabel(outcome)}</p>
                    {#if outcome.results}
                        {#if outcome.results.length}
                            <ul class="search-results">
                                {#each outcome.results as hit (hit.handle)}
                                    <li>{hit.title} <span>· {hit.owner}</span></li>
                                {/each}
                            </ul>
                        {:else}
                            <p>{$t("agent.noResults")}</p>
                        {/if}
                        {#if outcome.incomplete}<p>{$t("agent.partialResults")}</p>{/if}
                    {/if}
                </article>
            {/if}
        {/each}
        {#if pending}
            <section class="approval" aria-label={$t("agent.approval")}>
                <h3>{$t("agent.approval")}</h3>
                <p>{pending.proposal.title}</p>
                <pre>{pending.proposal.detail}</pre>
                {#if pending.proposal.shareSearch}<p class="notice">{$t("agent.shareSearch")}</p>{/if}
                <div class="approval-actions">
                    <Button size="xs" variant="outline" disabled={busy} onclick={reject}>{$t("agent.reject")}</Button>
                    <Button size="xs" disabled={busy} onclick={approve}>{$t("agent.approve")}</Button>
                </div>
            </section>
        {/if}
        {#if busy}<PanelFeedback kind="loading" message={$t("agent.thinking")} />{/if}
        {#if feedback}<p class="notice" role="status">{$t(feedback)}</p>{/if}
        {#if failure}<PanelFeedback kind="error" message={$t(failure)} />{/if}
    </div>

    <form class="composer" onsubmit={(event) => { event.preventDefault(); submit(); }}>
        <Textarea bind:value={prompt} aria-label={$t("agent.prompt")} placeholder={$t("agent.prompt")}
            maxlength={4000} rows={3} disabled={!configured || active} class="resize-none" />
        <Button size="sm" type="submit" disabled={!configured || active || !prompt.trim()}>
            <Send aria-hidden="true" data-icon="inline-start" />{$t("agent.send")}
        </Button>
    </form>
</div>

<style>
    .agent-view { display: flex; flex-direction: column; min-inline-size: 0; min-block-size: 14rem; height: min(68dvh, 42rem); color: var(--foreground); font-size: var(--milo-font-size); }
    .agent-view :global(.agent-toolbar) { flex: none; padding: var(--milo-space-4); border-block-end: var(--milo-border-width) solid var(--border); }
    .transcript { flex: 1 1 0; min-block-size: 0; min-inline-size: 0; overflow: auto; display: flex; flex-direction: column; gap: var(--milo-space-6); padding: var(--milo-space-6); overflow-wrap: anywhere; }
    .notice { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .welcome { display: grid; gap: var(--milo-space-4); justify-items: start; color: var(--muted-foreground); }
    .message { flex: none; min-inline-size: 0; }
    .message[data-role="user"], .approval { padding: var(--milo-space-4); background: var(--muted); border-radius: var(--milo-radius-surface); }
    .message[data-role="tool"] { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    h3 { font-weight: 600; margin-block-end: var(--milo-space-2); }
    .message p, .approval pre, .trace pre { white-space: pre-wrap; overflow-wrap: anywhere; }
    .approval { border: var(--milo-border-width) solid var(--border); display: grid; gap: var(--milo-space-4); }
    .approval pre, .trace pre { font-size: var(--milo-text-caption); }
    .trace { border-inline-start: var(--milo-border-width) solid var(--border); padding-inline-start: var(--milo-space-4); }
    .search-results { list-style: disc; padding-inline-start: var(--milo-space-8); }
    .search-results span { overflow-wrap: anywhere; }
    .approval-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: var(--milo-space-2); }
    .composer { flex: none; display: grid; gap: var(--milo-space-4); padding: var(--milo-space-4); border-block-start: var(--milo-border-width) solid var(--border); }
    .composer :global([data-slot="button"]) { justify-self: end; }
</style>

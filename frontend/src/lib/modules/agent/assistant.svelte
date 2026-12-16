<script lang="ts">
    import { onMount, onDestroy, tick } from "svelte";
    import { Bot, Plus } from "@lucide/svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Chat, Message as ChatMessage, MessageContent, Bubble, BubbleContent, PromptInput, Confirmation, ToolTrace } from "@milo-platform/ui/ai";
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
    let following = $state(true);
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
        scrollToLatest();
    }

    function scrollToLatest() {
        if (following) void tick().then(() => { if (following && list) list.scrollTop = list.scrollHeight; });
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
            scrollToLatest();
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
        following = true;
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
        following = true;
        audit = {};
        outcomes = {};
        tools.reset();
        failure = "";
        feedback = "";
        prompt = "";
    }
</script>

<div class="agent-view">
    <Toolbar class="agent-toolbar" aria-label={$t("agent.title")}>
        <span class="toolbar-title"><Bot aria-hidden="true" />{$t("agent.title")}</span>
        <Button size="icon-xs" variant="ghost" title={$t("agent.new")} aria-label={$t("agent.new")} disabled={active} onclick={newChat}>
            <Plus aria-hidden="true" />
        </Button>
    </Toolbar>

    <Chat bind:viewport={list} bind:following label={$t("agent.title")} latestLabel={$t("agent.latest")}>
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
                <ChatMessage align={message.role === "user" ? "end" : "start"}>
                    <MessageContent class="gap-1" role="group" aria-label={$t(message.role === "user" ? "agent.you" : "agent.assistant")}>
                        {#if message.role === "user"}
                            <Bubble align="end" variant="muted" class="self-end">
                                <BubbleContent class="whitespace-pre-wrap">{message.content}</BubbleContent>
                            </Bubble>
                        {:else}
                            <p class="whitespace-pre-wrap wrap-anywhere">{message.content}</p>
                        {/if}
                    </MessageContent>
                </ChatMessage>
            {/if}
            {#if message.tool_calls?.length && audit[index] && message.tool_calls[0] !== pending?.call}
                {@const outcome = outcomes[index + 1]}
                <ToolTrace title={audit[index].title} detail={audit[index].detail}
                    state={outcome ? outcome.ok ? "completed" : outcome.status === "rejected_by_user" ? "rejected" : "error" : "pending"}
                    statusLabel={outcome ? resultLabel(outcome) : $t("agent.requestedTool")}>
                    {#if outcome?.results}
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
                </ToolTrace>
            {:else if message.role === "tool" && outcomes[index] && !audit[index - 1]}
                <p class="notice">{resultLabel(outcomes[index])}</p>
            {/if}
        {/each}
        {#if pending}
            <Confirmation
                label={$t("agent.approval")}
                title={pending.proposal.title}
                detail={pending.proposal.detail}
                description={pending.proposal.shareSearch ? $t("agent.shareSearch") : undefined}
                approveLabel={$t("agent.approve")}
                rejectLabel={$t("agent.reject")}
                {busy} {approve} {reject}
            />
        {/if}
        {#if busy}<PanelFeedback kind="loading" message={$t("agent.thinking")} />{/if}
        {#if feedback}<p class="notice" role="status">{$t(feedback)}</p>{/if}
        {#if failure}<PanelFeedback kind="error" message={$t(failure)} />{/if}
    </Chat>

    <PromptInput bind:value={prompt} label={$t("agent.prompt")} sendLabel={$t("agent.send")} stopLabel={$t("agent.stop")}
        disabled={!configured} {active} {submit} {stop}>
        {#snippet controls()}
            <Select bind:value={mode} aria-label={$t("agent.mode")} disabled={active} class="min-w-0 text-xs">
                <option value="chat">{$t("agent.chat")}</option>
                <option value="agent">{$t("agent.agent")}</option>
            </Select>
        {/snippet}
    </PromptInput>
</div>

<style>
    .agent-view { display: flex; flex-direction: column; min-inline-size: 0; min-block-size: 14rem; height: min(68dvh, 42rem); color: var(--foreground); font-size: var(--milo-font-size); }
    .agent-view :global(.agent-toolbar) { flex: none; padding: var(--milo-space-4); border-block-end: var(--milo-border-width) solid var(--border); }
    .toolbar-title { display: flex; align-items: center; gap: var(--milo-space-3); min-width: 0; flex: 1; font-weight: 600; }
    .toolbar-title :global(svg) { flex: none; width: var(--milo-icon-size); height: var(--milo-icon-size); }
    .notice { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .welcome { display: grid; gap: var(--milo-space-4); justify-items: start; color: var(--muted-foreground); }
    .search-results { list-style: disc; padding-inline-start: var(--milo-space-8); }
    .search-results span { overflow-wrap: anywhere; }
</style>

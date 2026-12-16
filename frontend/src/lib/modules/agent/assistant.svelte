<script lang="ts">
    import { onDestroy, onMount, tick } from "svelte";
    import { get } from "svelte/store";
    import { chatHistory, type ChatSnapshot } from "./chat-history";
    import { Bot, History, Settings, SquarePen } from "@lucide/svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { Chat, Message as ChatMessage, MessageContent, Bubble, BubbleContent, PromptInput, Confirmation, ToolTrace, Plan as PlanCard } from "@milo-platform/ui/ai";
    import { Select } from "@milo-platform/ui/select";
    import { PanelFeedback } from "@milo-platform/ui/panel";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { agentAPI } from "$lib/platform/desktop/agent";
    import ContextInspector from "./context-inspector.svelte";
    import { citationParts, turnSources, type ContextReceipt } from "./context-receipt";
    import { contextBudget } from "./context-budget";
    import { knowledgeResources } from "../knowledge/resources";
    import { searchKnowledge, searchKnowledgeTitles } from "../knowledge/search";
    import { knowledgeSearchItems, type KnowledgeHit } from "../knowledge/search-data";
    import { graphNavigation, openGraphID } from "../knowledge/navigation";
    import { openResourceReference, resolveResources } from "@milo-platform/plugin-ui/integrations";
    import { parseResourceRef, resourceURI } from "@milo-platform/plugin-ui/resource";
    import { provider, accounts, models, apiConfigured, providerBusy, agentRunning, sameProvider, providerLoaded, refreshProviders, chooseModel } from "./providers";
    import type { ProviderSelection } from "./protocol";
    import { language, t } from "$lib/i18n";
    import { agentSettingsID, useAgentRegistry } from "./contributions";
    import { availableActions, createToolSession, modelMetadataProvider, type Proposal, type ToolResult } from "./tools";
    import { allowsTool, parsePlan, maxMessages, maxSearchResults, maxToolSteps, toolResult, type Message, type ToolCall, type Mode, type Plan, type ResourceContextApproval } from "./protocol";

    const registry = useAgentRegistry();
    const { entries, current } = chatHistory;
    let now = $state(Date.now());
    const relativeTime = $derived(new Intl.RelativeTimeFormat($language, { numeric: "auto", style: "short" }));
    function chatAge(updatedAt: number, currentTime: number) {
        const minutes = Math.max(0, Math.floor((currentTime - updatedAt) / 60_000));
        if (minutes < 60) return relativeTime.format(-minutes, "minute");
        const hours = Math.floor(minutes / 60);
        return hours < 24 ? relativeTime.format(-hours, "hour") : relativeTime.format(-Math.floor(hours / 24), "day");
    }
    let showAll = $state(false);
    let historyVisible = $state(true);
    let visibleChats = $derived(showAll ? $entries : $entries.slice(0, 3));
    const resourceAPI = knowledgeResources(registry.actions);
    const tools = createToolSession(registry.actions, registry.searches, async (query, signal, selection) => {
        const metadata = await searchKnowledgeTitles(query, maxSearchResults, signal);
        const selected: KnowledgeHit[] = [];
        if (selection?.size) {
            const refs = [...selection.keys()].map(parseResourceRef).filter(ref => ref !== undefined);
            for (const result of await resolveResources(resourceAPI, refs, signal)) {
                if (result.status === "available" && selection.get(resourceURI(result.ref)) === result.resource.revision) {
                    selected.push({ resource: result.resource, match: "content" });
                }
            }
        }
        const seen = new Set(selected.map(hit => resourceURI(hit.resource.ref)));
        const items = [...selected, ...metadata.items.filter(hit => !seen.has(resourceURI(hit.resource.ref)))].slice(0, maxSearchResults);
        const hits = knowledgeSearchItems({ ...metadata, items }, openGraphID).map(item => ({
            ...item, owner: parseResourceRef(item.resource)!.owner, provider: modelMetadataProvider,
        }));
        return { hits, incomplete: metadata.incomplete || selected.length !== (selection?.size ?? 0) };
    });
    const graphRoute = graphNavigation(registry.actions);
    let navigation: AbortController | undefined;
    let sourceError = $state(false);
    let sourceOpening = $state(false);
    let receipts = $state.raw<Record<number, ContextReceipt>>({});
    let citationSelection = $state.raw<{ index: number; key: string }>();

    async function openSource(address: string, graph = false) {
        if (active || sourceOpening) return;
        const ref = parseResourceRef(address);
        if (!ref) return;
        const request = new AbortController();
        navigation = request;
        sourceOpening = true;
        sourceError = false;
        try {
            if (graph) await graphRoute.local(address, request.signal);
            else await openResourceReference(resourceAPI, ref, request.signal);
        } catch { if (!request.signal.aborted) sourceError = true; }
        finally { if (navigation === request) { navigation = undefined; sourceOpening = false; } }
    }
    let conversationProvider = $state.raw<ProviderSelection>();
    const providerChanged = $derived(!!conversationProvider && !sameProvider(conversationProvider, $provider));
    const configured = $derived(!$providerBusy && !providerChanged && ($provider.provider === "api" ? $apiConfigured : !!$provider.model && $models.some((m) => m.slug === $provider.model) && $accounts.some((a) => a.clientId === $provider.account && a.connected)));
    let mode = $state<Mode>("ask");
    let prompt = $state("");
    let messages = $state.raw<Message[]>([]);
    let audit = $state.raw<Record<number, { title: string; detail: string }>>({});
    let outcomes = $state.raw<Record<number, ToolResult>>({});
    let plans = $state.raw<Record<number, Plan>>({});
    let streamText = $state("");
    let interrupted = $state.raw<Record<number, string>>({});
    let active = $state(false);
    let busy = $state(false);
    let shareRelations = $state(false);
    let searchReview = $state.raw<KnowledgeHit[]>();
    let selectedSearchMatches = $state.raw<ReadonlyMap<string, string>>(new Map());
    let reviewingSearch = $state(false);
    let searchReviewError = $state(false);
    let pending = $state.raw<{ call: ToolCall; proposal: Proposal }>();
    let feedback = $state("");
    let failure = $state("");
    let list = $state<HTMLDivElement>();
    let following = $state(true);
    let controller: AbortController | undefined;
    let steps = 0;

    let chatId = get(chatHistory.current) ?? crypto.randomUUID();
    chatHistory.setCurrent(chatId);

    function saveCurrent() {
        chatHistory.save(chatId, { messages, provider: conversationProvider, mode, prompt, audit, outcomes,
            receipts, plans, interrupted, feedback, failure });
    }

    function restore(snapshot?: ChatSnapshot) {
        navigation?.abort();
        navigation = undefined;
        sourceOpening = false;
        sourceError = false;
        citationSelection = undefined;
        messages = snapshot?.messages ?? [];
        conversationProvider = snapshot?.provider;
        mode = snapshot?.mode ?? mode;
        prompt = snapshot?.prompt ?? "";
        audit = snapshot?.audit ?? {};
        outcomes = snapshot?.outcomes ?? {};
        receipts = snapshot?.receipts ?? {};
        plans = snapshot?.plans ?? {};
        interrupted = snapshot?.interrupted ?? {};
        feedback = snapshot?.feedback ?? "";
        failure = snapshot?.failure ?? "";
        streamText = "";
        following = true;
        tools.reset();
        scrollToLatest();
    }

    function switchChat(id: string) {
        if (active || chatId === id) return;
        saveCurrent();
        chatId = id;
        restore(chatHistory.read(id));
        chatHistory.setCurrent(id);
        historyVisible = true;
    }

    restore(chatHistory.read(chatId));
    onMount(() => {
        if (!$providerLoaded) void refreshProviders();
        const timer = setInterval(() => { now = Date.now(); }, 60_000);
        return () => clearInterval(timer);
    });

    onDestroy(() => {
        if (active) stop();
        saveCurrent();
        navigation?.abort();
        controller?.abort();
        controller = undefined;
        agentRunning.set(false);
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
            case "content_approved":
            case "context_approved": return $t("agent.contextApproved");
            case "completed": return $t("agent.success");
            case "rejected_by_user": return $t("agent.rejected");
            case "step_limit": return $t("agent.limit");
            case "cancelled_effect_not_confirmed": return $t("agent.stopped");
            case "unavailable": return $t("agent.unavailable");
            default: return $t("agent.actionFailed");
        }
    }

    function preservePartial() {
        // Incomplete model text stays visible, but is never sent as conversation history.
        if (streamText && messages.length) interrupted = { ...interrupted, [messages.length - 1]: streamText };
        streamText = "";
    }

    function finish() {
        streamText = "";
        controller = undefined;
        active = false;
        agentRunning.set(false);
        busy = false;
        pending = undefined;
        saveCurrent();
    }

    async function advance(run: AbortController, resourceContext?: ResourceContextApproval) {
        if (!conversationProvider || !sameProvider(conversationProvider, $provider)) { failure = "agent.newChatForProvider"; finish(); return; }
        if (messages.length >= maxMessages - 1) {
            failure = "agent.historyLimit";
            finish();
            return;
        }
        busy = true;
        streamText = "";
        try {
            const { reply, receipt } = await agentAPI.complete({
                ...conversationProvider!,
                messages,
                mode,
                actions: mode !== "ask" ? availableActions(registry.actions, $t) : [],
                ...(resourceContext ? { resourceContext } : {}),
            }, run.signal, (text) => {
                if (controller !== run || run.signal.aborted) return;
                streamText = text;
                scrollToLatest();
            });
            if (controller !== run) return;
            streamText = "";
            if (receipt) receipts = { ...receipts, [messages.length]: receipt };
            append(reply);
            const call = reply.tool_calls?.[0];
            if (!call) { finish(); return; }
            if (call.function.name === "publish_plan") {
                const plan = mode === "plan" ? parsePlan(call.function.arguments) : undefined;
                if (plan) {
                    plans = { ...plans, [messages.length - 1]: plan };
                    append(toolResult(call, { ok: true, status: "plan_proposed", executed: false }));
                } else {
                    appendResult(call, { ok: false, status: "unavailable" });
                    failure = "agent.unavailable";
                }
                finish();
                return;
            }
            if (++steps > maxToolSteps) {
                appendResult(call, { ok: false, status: "step_limit" });
                feedback = "agent.limit";
                finish();
                return;
            }
            let proposal: Proposal | undefined;
            try {
                proposal = tools.proposal(call, mode, $t, $language);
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
            shareRelations = false;
            searchReview = undefined;
            selectedSearchMatches = new Map();
            reviewingSearch = false;
            searchReviewError = false;
            pending = { call, proposal };
            busy = false;
            scrollToLatest();
        } catch {
            if (controller !== run) return;
            preservePartial();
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
        conversationProvider = { ...$provider };
        active = true;
        agentRunning.set(true);
        append({ role: "user", content: value });
        saveCurrent();
        void advance(run);
    }

    async function reviewSearch() {
        const proposal = pending;
        const run = controller;
        if (proposal?.proposal.kind !== "search" || !run || reviewingSearch) return;
        reviewingSearch = true;
        searchReviewError = false;
        try {
            const result = await searchKnowledge(proposal.proposal.detail, maxSearchResults, run.signal);
            if (pending === proposal) searchReview = result.items.filter(item => item.match === "content");
        } catch {
            if (pending === proposal && !run.signal.aborted) searchReviewError = true;
        } finally {
            if (pending === proposal) reviewingSearch = false;
        }
    }

    function chooseSearchMatch(hit: KnowledgeHit, checked: boolean) {
        const address = resourceURI(hit.resource.ref);
        const selected = new Map(selectedSearchMatches);
        if (checked) selected.set(address, hit.resource.revision);
        else selected.delete(address);
        selectedSearchMatches = selected;
    }

    async function approve() {
        const proposal = pending;
        const run = controller;
        if (!proposal || !run || busy || !allowsTool(mode, proposal.call.function.name)) return;
        if (mode !== "agent" && proposal.proposal.kind !== "search" && proposal.proposal.kind !== "context") return;
        if (!conversationProvider || !sameProvider(conversationProvider, $provider)) { reject(); return; }
        const approval = proposal.proposal.contextApproval;
        const recipient = conversationProvider.provider === "api" ? { provider: "api" as const } : conversationProvider;
        const relations = shareRelations;
        const selection = selectedSearchMatches;
        busy = true;
        failure = "";
        try {
            const result = await proposal.proposal.run(run.signal, selection);
            if (controller !== run) return;
            pending = undefined;
            appendResult(proposal.call, result);
            if (!result.ok) {
                failure = "agent.actionFailed";
                finish();
                return;
            }
            feedback = proposal.proposal.kind === "search" ? "agent.searchDone" : proposal.proposal.kind === "context" ? "agent.contextApproved" : "agent.success";
            await advance(run, approval && { ...approval, relations, approvalId: crypto.randomUUID(), approvedAt: Date.now(), recipient });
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
        preservePartial();
        if (pending) appendResult(pending.call, { ok: false, status: "cancelled_effect_not_confirmed" });
        feedback = "agent.stopped";
        finish();
    }

    function continuePlan(plan: Plan) {
        if (active) return;
        mode = "agent";
        // Draft only. Sending is a separate user action; no tool is invoked here.
        prompt = [$t("agent.executePlan"), plan.title, ...plan.steps.map((step, index) => (index + 1) + ". " + step)].join("\n");
    }

    function newChat() {
        switchChat(crypto.randomUUID());
    }
</script>

<div class="agent-view">
    <Toolbar class="agent-toolbar" aria-label={$t("agent.title")}>
        <span class="toolbar-title">{$t("agent.chatHistory")}</span>
        <Button size="icon-xs" variant="ghost" title={$t("agent.chatHistory")} aria-label={$t("agent.chatHistory")}
            aria-expanded={historyVisible} onclick={() => { historyVisible = !historyVisible; }}>
            <History aria-hidden="true" />
        </Button>
        <Button size="icon-xs" variant="ghost" title={$t("agent.settings")} aria-label={$t("agent.settings")}
            onclick={() => void registry.actions.invoke({ id: agentSettingsID }, "milo.agent")}>
            <Settings aria-hidden="true" />
        </Button>
        <Button size="icon-xs" variant="ghost" title={$t("agent.new")} aria-label={$t("agent.new")} disabled={active} onclick={newChat}>
            <SquarePen aria-hidden="true" />
        </Button>
    </Toolbar>
    {#if historyVisible}
        <div class="recent-chats scrollbar-thin">
            {#each visibleChats as item (item.id)}
                <Button size="sm" variant="ghost" class={["w-full justify-start", $current === item.id && "bg-selection text-selection-foreground"]}
                    title={item.title} aria-current={$current === item.id ? "true" : undefined}
                    disabled={active && $current !== item.id} onclick={() => switchChat(item.id)}>
                    <span class="min-w-0 flex-1 truncate text-start">{item.title}</span>
                    <time datetime={new Date(item.updatedAt).toISOString()} class="shrink-0 text-xs text-muted-foreground">
                        {chatAge(item.updatedAt, now)}
                    </time>
                </Button>
            {/each}
            {#if !$entries.length}
                <p class="notice px-2">{$t("agent.noChats")}</p>
            {:else if $entries.length > 3}
                <Button variant="ghost" size="xs" class="justify-start text-muted-foreground"
                    onclick={() => { showAll = !showAll; }}>
                    {$t(showAll ? "agent.showRecent" : "agent.showAllChats", $entries.length)}
                </Button>
            {/if}
        </div>
    {/if}
    <div class="transcript" class:empty={!messages.length && configured && !active && !failure}>
    <Chat bind:viewport={list} bind:following label={$t("agent.title")} latestLabel={$t("agent.latest")}>
        <p class="notice">{$t("agent.privacy")}</p>
        {#if $providerBusy}
            <PanelFeedback kind="loading" message={$t("agent.connecting")} />
        {:else if providerChanged}
            <PanelFeedback kind="empty" message={$t("agent.newChatForProvider")} />
        {:else if !configured}
            <PanelFeedback kind="empty" message={$t("agent.chooseConnection")} />
            <Button size="sm" variant="outline" onclick={() => void registry.actions.invoke({ id: agentSettingsID }, "milo.agent")}>{$t("agent.settings")}</Button>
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
                            <p class="whitespace-pre-wrap wrap-anywhere">{#each citationParts(message.content, turnSources(messages, receipts, index)) as part}{@const target = part.target}{#if target}
                                <button type="button" class="citation" disabled={active || sourceOpening}
                                    title={target.kind === "fragment" ? target.fragment.title + " · " + target.fragment.excerpt.revision : target.source.resource.title}
                                    onclick={() => {
                                        if (target.kind === "fragment") citationSelection = { index: target.fragment.receiptIndex, key: target.fragment.key };
                                        else void openSource(target.source.address);
                                    }}>{part.text}</button>{:else}{part.text}{/if}{/each}</p>
                        {/if}
                    </MessageContent>
                </ChatMessage>
            {/if}
            {#if receipts[index]}
                <ContextInspector receipt={receipts[index]} selection={citationSelection?.index === index ? citationSelection : undefined} disabled={active || sourceOpening} open={(address) => void openSource(address)} graph={(address) => void openSource(address, true)} />
            {/if}
            {#if plans[index]}
                {@const plan = plans[index]}
                <PlanCard title={plan.title} summary={plan.summary} steps={plan.steps} label={$t("agent.plan")}
                    statusLabel={$t("agent.planProposed")} continueLabel={$t("agent.continuePlan")}
                    disabled={active} onContinue={() => continuePlan(plan)} />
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
            {#if interrupted[index]}
                <ChatMessage>
                    <MessageContent class="gap-1" role="group" aria-label={$t("agent.assistant")}>
                        <p class="whitespace-pre-wrap wrap-anywhere">{interrupted[index]}</p>
                        <p class="notice">{$t("agent.incompleteReply")}</p>
                    </MessageContent>
                </ChatMessage>
            {/if}
        {/each}
        {#if streamText}
            <ChatMessage>
                <MessageContent class="gap-1" role="group" aria-label={$t("agent.assistant")}>
                    <p class="whitespace-pre-wrap wrap-anywhere" aria-live="off">{streamText}</p>
                    <p class="notice" role="status">{$t("agent.streaming")}</p>
                </MessageContent>
            </ChatMessage>
        {/if}
        {#if pending}
            <Confirmation
                label={$t("agent.approval")}
                title={pending.proposal.title}
                detail={pending.proposal.detail}
                description={pending.proposal.kind === "context" ? (pending.proposal.contextApproval?.content
                    ? $t("agent.shareContent", contextBudget.fragments, contextBudget.contentSources, contextBudget.excerptBytes, contextBudget.bytes)
                    : $t("agent.shareContext", contextBudget.resources, contextBudget.bytes)) : pending.proposal.shareSearch ? $t("agent.shareSearch") : undefined}
                approveLabel={$t("agent.approve")}
                rejectLabel={$t("agent.reject")}
                {busy} {approve} {reject}
            >
                {#snippet permissions()}
                    {#if pending?.proposal.kind === "context"}
                        <label class="flex items-center gap-2 text-sm">
                            <Checkbox bind:checked={shareRelations} disabled={busy} />
                            {$t("agent.shareRelations", contextBudget.relations, contextBudget.depth)}
                        </label>
                    {:else if pending?.proposal.kind === "search"}
                        {#if searchReview === undefined}
                            <Button size="xs" variant="outline" disabled={busy || reviewingSearch} onclick={() => void reviewSearch()}>
                                {$t(reviewingSearch ? "agent.thinking" : "agent.reviewContentSearch")}
                            </Button>
                            {#if searchReviewError}<PanelFeedback kind="error" message={$t("agent.contentSearchFailed")} />{/if}
                        {:else if searchReview.length}
                            <fieldset class="grid gap-2">
                                <legend class="text-sm">{$t("agent.chooseContentMatches")}</legend>
                                {#each searchReview as hit (resourceURI(hit.resource.ref))}
                                    <label class="flex items-center gap-2 text-sm">
                                        <Checkbox disabled={busy} checked={selectedSearchMatches.has(resourceURI(hit.resource.ref))}
                                            onchange={(event) => chooseSearchMatch(hit, event.currentTarget.checked)} />
                                        <span class="min-w-0 wrap-anywhere">{hit.resource.title} · {resourceURI(hit.resource.ref)}</span>
                                    </label>
                                {/each}
                            </fieldset>
                        {:else}
                            <p class="text-sm">{$t("agent.noContentMatches")}</p>
                        {/if}
                    {/if}
                {/snippet}
            </Confirmation>
        {/if}
        {#if busy && !streamText}<PanelFeedback kind="loading" message={$t("agent.thinking")} />{/if}
        {#if feedback}<p class="notice" role="status">{$t(feedback)}</p>{/if}
        {#if failure}<PanelFeedback kind="error" message={$t(failure)} />{/if}
        {#if sourceError}<PanelFeedback kind="error" message={$t("knowledge.openFailed")} />{/if}
    </Chat>
    </div>

    <PromptInput bind:value={prompt} label={$t("agent.prompt")} sendLabel={$t("agent.send")} stopLabel={$t("agent.stop")}
        disabled={!configured} {active} {submit} {stop}>
        {#snippet controls()}
            <Select bind:value={mode} aria-label={$t("agent.mode")} disabled={active} class="min-w-0 text-xs">
                <option value="ask">{$t("agent.ask")}</option>
                <option value="plan">{$t("agent.plan")}</option>
                <option value="agent">{$t("agent.agent")}</option>
            </Select>
            {#if $provider.provider === "chatgpt" && $models.length}
                <Select value={$provider.model ?? ""} aria-label={$t("agent.model")} disabled={active || $providerBusy}
                    class="min-w-0 max-w-full text-xs" onchange={(event) => chooseModel(event.currentTarget.value)}>
                    {#each $models as model (model.slug)}<option value={model.slug}>{model.display_name}</option>{/each}
                </Select>
            {/if}
        {/snippet}
    </PromptInput>
    <p class="mode-hint">{$t("agent.modeHint." + mode)}</p>
</div>

<style>
    .agent-view { display: flex; flex-direction: column; min-inline-size: 0; min-block-size: 0; flex: 1 1 0; overflow: hidden; color: var(--foreground); font-size: var(--milo-font-size); }
    .agent-view :global(.agent-toolbar) { flex: none; padding: var(--milo-space-4); border-block-end: var(--milo-border-width) solid var(--border); }
    .toolbar-title { display: flex; align-items: center; gap: var(--milo-space-3); min-width: 0; flex: 1; font-weight: 600; }
    .recent-chats { display: flex; flex-direction: column; flex: none; max-height: 32%; overflow: auto; padding: var(--milo-space-2); }
    .transcript { display: flex; flex-direction: column; flex: 1 1 0; min-height: 0; }
    .transcript.empty :global([data-slot="message-scroller-content"]) { min-height: 100%; }
    .transcript.empty .welcome { flex: 1; align-content: center; justify-items: center; text-align: center; }
    .citation { color: var(--primary); text-decoration: underline; cursor: pointer; }
    .citation:disabled { cursor: default; opacity: .7; }
    .notice { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .welcome :global(svg) { width: 3rem; height: 3rem; opacity: .5; }
    .welcome { display: grid; gap: var(--milo-space-4); justify-items: start; color: var(--muted-foreground); }
    .search-results { list-style: disc; padding-inline-start: var(--milo-space-8); }
    .search-results span { overflow-wrap: anywhere; }
    .mode-hint { padding: 0 var(--milo-space-4) var(--milo-space-3); color: var(--muted-foreground); font-size: var(--milo-text-caption); }
</style>

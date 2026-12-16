<script lang="ts">
    import { onDestroy, onMount, tick, untrack } from "svelte";
    import { get } from "svelte/store";
    import { chatHistory, historyVisible, type ChatSnapshot } from "./chat-history";
    import { Bot, MessageSquare, Settings, SquarePen, Mic, Square, X, LoaderCircle, Volume2 } from "@lucide/svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { Chat, Message as ChatMessage, MessageContent, MessageFooter, Bubble, BubbleContent, PromptInput, AccessSwitcher, Confirmation, ToolTrace, VoiceButton, VoiceSession, Plan as PlanCard } from "@milo-platform/ui/ai";
    import { Select } from "@milo-platform/ui/select";
    import { PanelFeedback } from "@milo-platform/ui/panel";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { agentAPI } from "$lib/platform/desktop/agent";
    import { AudioPlayer } from "@milo-platform/ui/audio";
    import { audioState, refreshAudio } from "../audio/state";
    import { audioSettingsPageID } from "../audio/contributions";
    import { createVoiceAudio, streamVoice, voiceAvailable, voiceTurn, type VoicePhase } from "../audio/voice";
    import type { Config } from "../../../../bindings/github.com/pavlith/milo/services/audio/models";
    import { audioSupport, outputDevice } from "../audio/devices";
    import { audioAPI } from "$lib/platform/desktop/audio";
    import { microphoneAvailable, recordMicrophone, encodeRecording, appendTranscript, recordingCapture } from "../audio/recording";
    import { createSpeechSession, spokenText, type SpeechState } from "../audio/speech";
    import ContextInspector from "./context-inspector.svelte";
    import { citationParts, turnSources, type ContextReceipt } from "./context-receipt";
    import { contextBudget } from "./context-budget";
    import { knowledgeResources } from "../graph/resources";
    import { searchKnowledge, searchKnowledgeTitles } from "../graph/search";
    import { knowledgeSearchItems, type KnowledgeHit } from "../graph/search-data";
    import { graphNavigation, openGraphID } from "../graph/navigation";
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
    let microphoneReady = $state(false);
    const transcriptionReady = $derived($audioState?.diagnostics.Transcription.Ready ?? false);
    const speechReady = $derived($audioState?.diagnostics.Speech.Ready ?? false);
    let speechState = $state.raw<SpeechState>({ phase: "idle" });
    const speech = createSpeechSession((text, signal) => audioAPI.speak(text, signal, voice?.config.Realtime === "offline"),
        state => { speechState = state; });

    function speakMessage(index: number) {
        if (!speechReady || active || voice || dictationPhase !== "idle") return;
        const message = messages[index];
        if (message?.role !== "assistant" || !message.content || message.tool_calls?.length) return;
        const text = spokenText(citationParts(message.content, turnSources(messages, receipts, index)));
        void speech.start(index, text);
    }
    type VoiceRun = {
        audio: ReturnType<typeof createVoiceAudio>;
        config: Config;
        turn?: AbortController;
        transport?: Promise<unknown>;
    };
    let voice = $state.raw<VoiceRun>();
    let voiceTurnOwner: VoiceRun | undefined;
    let voicePhase = $state<VoicePhase>("connecting");
    let voiceLevel = $state(0);
    let voicePartial = $state("");
    let voiceError = $state("");
    let localModel = $state(false);
    const offline = $derived($audioState?.config.Realtime === "offline");
    const localText = $derived($provider.provider === "api" && localModel);
    const realtimeReady = $derived(!!$audioState?.diagnostics.Realtime.Ready && (!offline || localText));
    const voiceSupported = audioSupport().capture && voiceAvailable();

    function voiceStatus(phase: VoicePhase, level = 0, partial = "") {
        voicePhase = phase;
        voiceLevel = level;
        voicePartial = partial;
    }

    async function listenVoice(run: VoiceRun) {
        run.turn?.abort();
        const turn = new AbortController();
        run.turn = turn;
        try {
            await run.transport?.catch(() => {});
            if (voice !== run || run.turn !== turn || turn.signal.aborted) return;
            const transport = voiceTurn(run.audio, run.config, turn.signal, (phase, level, partial) => {
                if (voice === run && run.turn === turn && !turn.signal.aborted) voiceStatus(phase, level, partial);
            });
            run.transport = transport;
            const value = (await transport).trim();
            if (voice !== run || run.turn !== turn || turn.signal.aborted) return;
            if (!value) {
                void listenVoice(run);
                return;
            }
            if (value.length > 4000 || !startMessage(value, run)) {
                if (voice === run) { endVoice(); voiceError = "audio.voiceTranscriptError"; }
            }
        } catch {
            if (voice === run && run.turn === turn && !turn.signal.aborted) {
                endVoice();
                voiceError = "audio.voiceError";
            }
        }
    }

    function startVoice() {
        const config = $audioState?.config;
        if (!config || !configured || active || !realtimeReady || !voiceSupported || dictationPhase !== "idle") return;
        speech.stop();
        voiceError = "";
        try {
            const run = { audio: createVoiceAudio(), config };
            voice = run;
            void listenVoice(run);
        } catch { voiceError = "audio.voiceError"; }
    }

    function endVoice() {
        const run = voice;
        if (!run) return;
        voice = undefined;
        run.turn?.abort();
        run.audio.close();
        speech.stop();
        if (voiceTurnOwner === run) stop();
    }

    function muteVoice() {
        if (!voice) return;
        if (voicePhase === "muted") { void listenVoice(voice); return; }
        voice.turn?.abort();
        voiceStatus("muted");
    }

    function interruptVoice() {
        if (!voice || pending) return;
        const run = voice;
        run.turn?.abort();
        speech.stop();
        if (voiceTurnOwner === run) stop();
        void listenVoice(run);
    }

    async function voiceReply(run: VoiceRun, index: number) {
        const answer = messages[index];
        const text = answer?.role === "assistant" && answer.content && !answer.tool_calls?.length
            ? spokenText(citationParts(answer.content, turnSources(messages, receipts, index))) : "";
        if (!text || !run.config.AutoSpeak || !speechReady || failure) {
            void listenVoice(run);
            return;
        }
        const turn = new AbortController();
        run.turn = turn;
        if (run.config.TTS !== "openai") {
            voiceStatus("speaking");
            await speech.start(index, text);
            if (voice === run && !turn.signal.aborted && getSpeechPhase() !== "ready") {
                endVoice();
                voiceError = "audio.voicePlaybackError";
            }
            return;
        }
        try {
            const transport = streamVoice(run.audio, run.config, text, turn.signal, () => voiceStatus("speaking"));
            run.transport = transport;
            await transport;
            if (voice === run && !turn.signal.aborted) void listenVoice(run);
        } catch {
            if (voice === run && !turn.signal.aborted) {
                endVoice();
                voiceError = "audio.voicePlaybackError";
            }
        }
    }

    function getSpeechPhase() { return speechState.phase; }

    function finishVoicePlayback() {
        speech.stop();
        if (voice) void listenVoice(voice);
    }

    $effect(() => {
        if (voice && (!configured || !realtimeReady || voice.config !== $audioState?.config)) untrack(endVoice);
        if (!speechReady && speechState.phase !== "idle") untrack(speech.stop);
    });

    let dictationPhase = $state<"idle" | "permission" | "recording" | "transcribing">("idle");
    let dictationError = $state("");
    let dictation: { cancel: AbortController; finish: AbortController } | undefined;

    function cancelDictation() {
        const run = dictation;
        dictation = undefined;
        run?.cancel.abort();
        dictationPhase = "idle";
        dictationError = "";
    }

    async function startDictation() {
        const config = $audioState?.config;
        if (!configured || active || voice || dictation || !microphoneReady || !transcriptionReady || !config) return;
        speech.stop();
        dictationError = "";
        const run = { cancel: new AbortController(), finish: new AbortController() };
        dictation = run;
        const signal = run.cancel.signal;
        dictationPhase = "permission";
        try {
            const blob = await recordMicrophone(signal, run.finish.signal, () => {
                if (dictation === run) dictationPhase = "recording";
            }, recordingCapture(config));
            if (dictation !== run || signal.aborted) return;
            dictationPhase = "transcribing";
            const encoded = await encodeRecording(blob, signal);
            const text = await audioAPI.transcribe(encoded, blob.type, signal);
            if (dictation !== run || signal.aborted) return;
            // Dictation updates only the draft. Sending always requires a separate action.
            prompt = appendTranscript(prompt, text);
            saveCurrent();
        } catch (error) {
            if (dictation === run && !signal.aborted) {
                const code = error instanceof Error ? error.message : "";
                dictationError = code === "recordingLimit" ? "agent.dictationLimit" :
                    code === "draftLimit" ? "agent.dictationDraftLimit" :
                    code === "empty" ? "agent.dictationEmpty" :
                    dictationPhase === "permission" ? "agent.microphoneFailed" : "agent.dictationFailed";
            }
        } finally {
            if (dictation === run) {
                dictation = undefined;
                dictationPhase = "idle";
            }
        }
    }

    function finishDictation() {
        if (dictationPhase !== "recording") return;
        dictation?.finish.abort();
    }

    $effect(() => {
        if ((!configured || !transcriptionReady) && dictationPhase !== "idle") cancelDictation();
    });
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
        endVoice();
        voiceError = "";
        cancelDictation();
        speech.stop();
        saveCurrent();
        chatId = id;
        restore(chatHistory.read(id));
        chatHistory.setCurrent(id);
        historyVisible.set(true);
    }

    restore(chatHistory.read(chatId));
    onMount(() => {
        if (!$providerLoaded) void refreshProviders();
        microphoneReady = microphoneAvailable();
        void refreshAudio().catch(() => {});
        let mounted = true;
        void agentAPI.localAPI().then(local => { if (mounted) localModel = local; }).catch(() => {});
        const timer = setInterval(() => { now = Date.now(); }, 60_000);
        return () => { mounted = false; clearInterval(timer); };
    });

    onDestroy(() => {
        endVoice();
        speech.stop();
        cancelDictation();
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
        const run = voiceTurnOwner;
        voiceTurnOwner = undefined;
        if (run && voice === run) void voiceReply(run, messages.length - 1);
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
                ...(voiceTurnOwner?.config.Realtime === "offline" ? { requireLocal: true } : {}),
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
            if (voiceTurnOwner) voiceStatus("approval");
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
        if (voice) return;
        if (startMessage(prompt.trim())) { prompt = ""; saveCurrent(); }
    }

    function startMessage(value: string, fromVoice?: VoiceRun): boolean {
        if (!configured || active || dictationPhase !== "idle" || !value) return false;
        if (messages.length >= maxMessages - 2) { failure = "agent.historyLimit"; return false; }
        if (fromVoice) voiceStatus("working");
        voiceTurnOwner = fromVoice;
        speech.stop();
        failure = "";
        feedback = "";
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
        return true;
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
            if (voiceTurnOwner) voiceStatus("working");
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
            if (voiceTurnOwner) voiceStatus("working");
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
        voiceTurnOwner = undefined;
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
    <PrimarySidebar class="recent-chats" aria-label={$t("agent.chatHistory")}>
        <SidebarMenu>
            <li>
                <NavigationItem label={$t("agent.new")} disabled={active} onclick={newChat}>
                    {#snippet icon()}<SquarePen aria-hidden="true" />{/snippet}
                </NavigationItem>
            </li>
            {#if $historyVisible}
                {#each visibleChats as item (item.id)}
                    <li>
                        <NavigationItem label={item.title} selected={$current === item.id}
                            disabled={active && $current !== item.id} onclick={() => switchChat(item.id)}>
                            {#snippet icon()}<MessageSquare aria-hidden="true" />{/snippet}
                            {#snippet badge()}
                                <time datetime={new Date(item.updatedAt).toISOString()}>{chatAge(item.updatedAt, now)}</time>
                            {/snippet}
                        </NavigationItem>
                    </li>
                {/each}
                {#if $entries.length > 3}
                    <li>
                        <NavigationItem label={$t(showAll ? "agent.showRecent" : "agent.showAllChats", $entries.length)}
                            onclick={() => { showAll = !showAll; }} />
                    </li>
                {/if}
            {/if}
        </SidebarMenu>
        {#if $historyVisible && !$entries.length}
            <SidebarFeedback state="empty" message={$t("agent.noChats")} />
        {/if}
    </PrimarySidebar>
    <div class="transcript" class:empty={!messages.length && configured && !active && !failure}>
    <Chat bind:viewport={list} bind:following label={$t("agent.title")} latestLabel={$t("agent.latest")}>
        {#if $providerBusy}
            <PanelFeedback kind="loading" message={$t("agent.connecting")} />
        {:else if providerChanged}
            <PanelFeedback kind="empty" message={$t("agent.newChatForProvider")} />
        {:else if configured && !messages.length}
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
                            {#if !message.tool_calls?.length && speechReady}
                                {#if speechState.phase !== "idle" && speechState.index === index}
                                    {#if speechState.phase === "ready"}
                                        {#key speechState.url}
                                            <AudioPlayer src={speechState.url} volume={$audioState?.config.Volume} rate={$audioState?.config.Rate}
                                                prepare={element => outputDevice(element, $audioState?.config.Output ?? "")} label={$t("agent.audioPlayer")}
                                                playLabel={$t("agent.audioPlay")} pauseLabel={$t("agent.audioPause")}
                                                stopLabel={$t("agent.audioStop")} seekLabel={$t("agent.audioSeek")}
                                                loadingLabel={$t("agent.audioLoading")} errorLabel={$t("agent.audioPlaybackFailed")}
                                                onStop={voice ? finishVoicePlayback : speech.stop} onEnded={voice ? finishVoicePlayback : undefined} />
                                        {/key}
                                    {:else if speechState.phase === "loading"}
                                        <MessageFooter>
                                            <LoaderCircle class="size-4 animate-spin" aria-hidden="true" />
                                            <span class="notice" role="status">{$t("agent.audioSynthesizing")}</span>
                                            <Button size="icon-xs" variant="ghost" aria-label={$t("agent.audioStop")} title={$t("agent.audioStop")} onclick={speech.stop}>
                                                <X aria-hidden="true" />
                                            </Button>
                                        </MessageFooter>
                                    {:else}
                                        <p class="notice text-destructive" role="alert">{$t("agent.audioSynthesisFailed")}</p>
                                        <Button size="xs" variant="ghost" onclick={() => speakMessage(index)} disabled={active || !!voice || dictationPhase !== "idle"}>
                                            <Volume2 aria-hidden="true" />{$t("agent.audioRetry")}
                                        </Button>
                                    {/if}
                                {:else}
                                    <MessageFooter>
                                        <Button size="icon-xs" variant="ghost" title={$t("agent.audioReadAloud")} aria-label={$t("agent.audioReadAloud")}
                                            disabled={active || !!voice || dictationPhase !== "idle"} onclick={() => speakMessage(index)}>
                                            <Volume2 aria-hidden="true" />
                                        </Button>
                                    </MessageFooter>
                                {/if}
                            {/if}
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

    {#if dictationPhase !== "idle"}
        <p class="dictation-status" role="status">{$t("agent.dictation." + dictationPhase)}</p>
    {:else if dictationError}
        <p class="dictation-status text-destructive" role="alert">{$t(dictationError)}</p>
    {/if}
    {#if voice}
        {@const capture = voicePhase === "connecting" || voicePhase === "listening" || voicePhase === "recognizing"}
        <VoiceSession label={$t("audio.voice." + voicePhase) + (offline ? " · " + $t("audio.local") : "")} level={voiceLevel} partial={voicePartial}
            capturing={capture} muteLabel={$t(voicePhase === "muted" ? "audio.unmute" : "audio.mute")}
            toggleMute={capture || voicePhase === "muted" ? muteVoice : undefined}
            interruptLabel={$t("audio.interrupt")} interrupt={voicePhase === "working" || voicePhase === "speaking" ? interruptVoice : undefined} />
    {:else if voiceError}
        <p class="dictation-status text-destructive" role="alert">{$t(voiceError)}</p>
    {/if}
    <PromptInput bind:value={prompt} label={$t("agent.prompt")} sendLabel={$t("agent.send")} stopLabel={$t("agent.stop")}
        disabled={!configured || !!voice || dictationPhase !== "idle"} {active} {submit} stop={voice ? endVoice : stop}>
        {#snippet controls()}
            {#if !configured && !providerChanged && !$providerBusy}
                <Button size="icon-sm" variant="ghost" title={$t("agent.settings")} aria-label={$t("agent.settings")}
                    onclick={() => void registry.actions.invoke({ id: agentSettingsID }, "milo.agent")}>
                    <Settings aria-hidden="true" />
                </Button>
            {/if}
            <AccessSwitcher bind:value={mode} label={$t("agent.mode")} disabled={active || !!voice}
                options={[
                    { value: "ask", label: $t("agent.ask"), description: $t("agent.modeHint.ask") },
                    { value: "plan", label: $t("agent.plan"), description: $t("agent.modeHint.plan") },
                    { value: "agent", label: $t("agent.agent"), description: $t("agent.modeHint.agent") },
                ]} />
            {#if $provider.provider === "chatgpt" && $models.length}
                <Select value={$provider.model ?? ""} aria-label={$t("agent.model")} disabled={active || !!voice || $providerBusy}
                    class="model-switcher min-w-0 max-w-full text-xs" onchange={(event) => chooseModel(event.currentTarget.value)}>
                    {#each $models as model (model.slug)}<option value={model.slug}>{model.display_name}</option>{/each}
                </Select>
            {/if}
        {/snippet}
        {#snippet trailingControls()}
            {#if dictationPhase === "recording"}
                <Button size="icon-sm" variant="outline" class="rounded-full" title={$t("agent.dictationFinish")} aria-label={$t("agent.dictationFinish")} onclick={finishDictation}>
                    <Square aria-hidden="true" />
                </Button>
            {:else if dictationPhase !== "idle"}
                <LoaderCircle class="size-4 animate-spin" aria-hidden="true" />
            {:else}
                <Button size="icon-sm" variant="ghost" title={$t(!microphoneReady ? "agent.microphoneUnsupported" : !transcriptionReady ? "agent.dictationUnconfigured" : "agent.dictationStart")}
                    aria-label={$t("agent.dictationStart")} disabled={!configured || active || !!voice || !microphoneReady || !transcriptionReady}
                    onclick={() => void startDictation()}>
                    <Mic aria-hidden="true" />
                </Button>
            {/if}
            {#if dictationPhase !== "idle"}
                <Button size="icon-sm" variant="ghost" title={$t("agent.dictationCancel")} aria-label={$t("agent.dictationCancel")} onclick={cancelDictation}>
                    <X aria-hidden="true" />
                </Button>
            {/if}
            <VoiceButton active={!!voice} disabled={!voice && (!configured || active || dictationPhase !== "idle" || !voiceSupported)}
                label={$t(voice ? "audio.endVoice" : realtimeReady ? (offline ? "audio.startOffline" : "audio.startRemote") : "audio.configureVoice")}
                toggle={() => {
                    if (voice) endVoice();
                    else if (realtimeReady) startVoice();
                    else void registry.actions.invoke({ id: audioSettingsPageID }, "milo.audio");
                }} />
        {/snippet}
    </PromptInput>
</div>

<style>
    .agent-view { display: flex; flex-direction: column; min-inline-size: 0; min-block-size: 0; flex: 1 1 0; overflow: hidden; color: var(--foreground); font-size: var(--milo-font-size); }
    .agent-view :global(.recent-chats) { flex: none; max-height: 32%; overflow: auto; }
    .agent-view :global(.model-switcher) { flex: 0 1 auto; max-inline-size: 45%; border-radius: 999px; }
    .transcript { display: flex; flex-direction: column; flex: 1 1 0; min-height: 0; }
    .transcript.empty :global([data-slot="message-scroller-content"]) { min-height: 100%; }
    .transcript.empty .welcome { flex: 1; align-content: center; justify-items: center; text-align: center; }
    .citation { color: var(--primary); text-decoration: underline; cursor: pointer; }
    .citation:disabled { cursor: default; opacity: .7; }
    .dictation-status { padding: 0 var(--milo-space-4); font-size: var(--milo-text-caption); overflow-wrap: anywhere; }
    .notice { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .welcome :global(svg) { width: 3rem; height: 3rem; opacity: .5; }
    .welcome { display: grid; gap: var(--milo-space-4); justify-items: start; color: var(--muted-foreground); }
    .search-results { list-style: disc; padding-inline-start: var(--milo-space-8); }
    .search-results span { overflow-wrap: anywhere; }
</style>

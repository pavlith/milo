<script lang="ts">
    import { MessageSquare, Plus, Settings } from "@lucide/svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { t } from "$lib/i18n";
    import { chatHistory } from "./chat-history";
    import { agentRunning } from "./providers";
    import { agentOpenID, agentSettingsID } from "./contributions";

    const actions = useActions();
    const { entries, current } = chatHistory;

    function select(id: string) {
        if ($agentRunning && $current !== id) return;
        if ($current !== id) chatHistory.select(id);
        void actions.invoke({ id: agentOpenID }, "milo.agent");
    }
</script>

<div class="flex min-h-0 flex-1 flex-col gap-2 p-2">
    <Toolbar aria-label={$t("agent.title")} class="gap-1">
        <Button class="min-w-0 flex-1 justify-start" size="sm" variant="outline"
            disabled={$agentRunning} onclick={() => select(crypto.randomUUID())}>
            <Plus />{$t("agent.new")}
        </Button>
        <Button size="icon-sm" variant="ghost" title={$t("tab.settings")} aria-label={$t("tab.settings")}
            onclick={() => void actions.invoke({ id: agentSettingsID }, "milo.agent")}>
            <Settings />
        </Button>
    </Toolbar>
    <div class="px-2 pt-2 text-xs font-medium text-muted-foreground">{$t("agent.chatHistory")}</div>
    {#if !$entries.length}
        <p class="px-2 py-2 text-xs text-muted-foreground">{$t("agent.noChats")}</p>
    {:else}
        <ul class="flex min-w-0 flex-col gap-0.5">
            {#each $entries as item (item.id)}
                <li class="min-w-0">
                    <Button variant="ghost" size="sm"
                        class={["w-full justify-start", $current === item.id && "bg-selection text-selection-foreground"]}
                        title={item.title} aria-current={$current === item.id ? "true" : undefined}
                        disabled={$agentRunning && $current !== item.id} onclick={() => select(item.id)}>
                        <MessageSquare class="shrink-0" />
                        <span class="min-w-0 flex-1 truncate text-start">{item.title}</span>
                    </Button>
                </li>
            {/each}
        </ul>
    {/if}
    <p class="px-2 text-xs text-muted-foreground">{$t("agent.sessionHistory")}</p>
</div>

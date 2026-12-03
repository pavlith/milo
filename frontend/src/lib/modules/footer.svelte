<script lang="ts">
    import ContributionContent from "$lib/components/contribution-content.svelte";
    import { horizontalScroll } from "$lib/components/horizontal-scroll";
    import type { EditorStatus, StatusItem } from "$lib/contributions";
    import { t } from "$lib/i18n";
    import { useSystemState } from "$lib/modules/system-state";
    import { editorStatusID, preference } from "./settings/state";
    const { settings } = useSystemState();

    let { title, group, dirty, items }: EditorStatus & { items: readonly StatusItem[] } = $props();
    let start = $derived(items.filter(({ align, pinned }) => !pinned && align === "start"));
    let end = $derived(items.filter(({ align, pinned }) => !pinned && align !== "start"));
    let pinned = $derived(items.filter((entry) => entry.pinned));
</script>

<footer
    data-region="footer"
    class="bg-sidebar text-muted-foreground h-status-bar @container/status-bar flex shrink-0 items-center gap-1 overflow-hidden border-t px-1 text-xs"
>
    {#if preference($settings, editorStatusID)?.value.enabled ?? true}
        <div class="flex max-w-2/5 min-w-0 shrink items-center gap-1.5 px-1" title={$t(title)}>
            {#if group !== undefined}<span class="hidden shrink-0 @sm/status-bar:inline">
                    {$t("workbench.editor.group", group)}
                </span>{/if}
            <span class="min-w-0 truncate">{$t(title)}</span>
            {#if dirty}<span class="text-foreground shrink-0">{$t("workbench.editor.dirty")}</span>{/if}
        </div>
    {/if}
    <div use:horizontalScroll class="min-w-0 flex-1 scrollbar-none overflow-x-auto">
        <div class="flex w-max min-w-full items-center gap-1">
            {#each start as entry (entry)}
                <div class="flex shrink-0 items-center">
                    <ContributionContent {entry} props={{}} />
                </div>
            {/each}
            <div class="ml-auto flex shrink-0 items-center gap-1">
                {#each end as entry (entry)}
                    <div class="flex shrink-0 items-center">
                        <ContributionContent {entry} props={{}} />
                    </div>
                {/each}
            </div>
        </div>
    </div>
    {#each pinned as entry (entry)}
        <ContributionContent {entry} props={{}} />
    {/each}
</footer>

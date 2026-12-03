<script lang="ts">
    import ContributionContent from "$lib/components/contribution-content.svelte";
    import type { EditorStatus, StatusItem } from "$lib/contributions";
    import { t } from "$lib/i18n";
    import { editorStatusID, preference, settings } from "./settings/state";

    let { title, group, dirty, items }: EditorStatus & { items: readonly StatusItem[] } = $props();
</script>

<footer
    data-region="footer"
    class="bg-sidebar text-muted-foreground h-status-bar flex shrink-0 items-center gap-3 border-t px-2 text-xs"
>
    {#if preference($settings, editorStatusID)?.value.enabled ?? true}
        {#if group !== undefined}<span class="shrink-0">{$t("workbench.editor.group", group)}</span>{/if}
        <span class="truncate">{title}</span>
        {#if dirty}<span class="shrink-0">{$t("workbench.editor.dirty")}</span>{/if}
    {/if}
    {#each items.filter(({ align }) => align === "start") as entry (entry.id)}
        <ContributionContent {entry} props={{}} />
    {/each}
    <div class="ml-auto flex shrink-0 items-center gap-1">
        {#each items.filter(({ align }) => align !== "start") as entry (entry.id)}
            <ContributionContent {entry} props={{}} />
        {/each}
    </div>
</footer>

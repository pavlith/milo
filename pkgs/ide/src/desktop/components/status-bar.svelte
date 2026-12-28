<script lang="ts">
    import type { Snippet } from 'svelte';
    import { Toolbar } from '@milo-platform/ui/toolbar';
    import ContributionContent from '@pavlith/ide/presentation/contribution-content.svelte';
    import { horizontalScroll } from '@pavlith/ide/presentation/horizontal-scroll';
    import type { EditorStatus, StatusItem } from '@pavlith/ide/runtime/contributions';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();

    let {
        title = '',
        group,
        dirty,
        items = [],
        children,
        showEditorStatus = true,
    }: Partial<EditorStatus> & {
        children?: Snippet;
        items?: readonly StatusItem[];
        showEditorStatus?: boolean;
    } = $props();
    let start = $derived(items.filter(({ align, pinned }) => !pinned && align === 'start'));
    let end = $derived(items.filter(({ align, pinned }) => !pinned && align !== 'start'));
    let pinned = $derived(items.filter((entry) => entry.pinned));
</script>

<footer
    data-region="footer"
    class="bg-sidebar text-muted-foreground h-status-bar @container/status-bar flex shrink-0 items-center gap-1 overflow-hidden border-t px-1 text-xs"
>
    {#if children}{@render children()}{:else}
        {#if showEditorStatus}
            <div class="flex max-w-2/5 min-w-0 shrink items-center gap-1.5 px-1" title={$t(title)}>
                {#if group !== undefined}<span class="hidden shrink-0 @sm/status-bar:inline">
                        {$t('workbench.editor.group', group)}
                    </span>{/if}
                <span class="min-w-0 truncate">{$t(title)}</span>
                {#if dirty}<span class="text-foreground shrink-0">
                        {$t('workbench.editor.dirty')}
                    </span>{/if}
            </div>
        {/if}
        <div use:horizontalScroll class="min-w-0 flex-1 scrollbar-none overflow-x-auto">
            <Toolbar variant="chrome" class="w-max min-w-full">
                {#each start as entry (entry)}
                    <div class="flex shrink-0 items-center">
                        <ContributionContent {entry} props={{}} />
                    </div>
                {/each}
                <Toolbar variant="chrome" class="ms-auto shrink-0">
                    {#each end as entry (entry)}
                        <div class="flex shrink-0 items-center">
                            <ContributionContent {entry} props={{}} />
                        </div>
                    {/each}
                </Toolbar>
            </Toolbar>
        </div>
        {#each pinned as entry (entry)}
            <ContributionContent {entry} props={{}} />
        {/each}
    {/if}
</footer>

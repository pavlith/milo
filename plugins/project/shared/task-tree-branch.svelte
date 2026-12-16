<script lang="ts">
    import type { Snippet } from "svelte";
    import { untrack } from "svelte";
    import { TreeToggle } from "@milo-platform/view/tree";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { paged } from "@milo-platform/view/pagination";
    import { Button } from "@milo-platform/ui/button";
    import TaskTreeBranch from "./task-tree-branch.svelte";
    import { filters, type Filters, type Task, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { task, client, locale, sort, epoch, row }: {
        task: Task; client: TaskClient; locale: Locale; sort: Filters["sort"]; epoch: number;
        row: Snippet<[Task]>;
    } = $props();

    let expanded = $state(false);
    const controls = $props.id();
    const t = $derived(translator(locale));
    const children = paged((after, signal) => client.list({ ...filters(), parent: task.id, sort }, after, signal), "", (item: Task) => item.id);
    $effect(() => {
        if (!expanded || !task.childCount) {
            untrack(() => children.invalidate(true));
            return;
        }
        epoch;
        sort;
        untrack(() => { void children.refresh(); });
        return () => children.invalidate();
    });
</script>

<ListItem class="task-tree-node">
    <div class="tree-row">
        {#if task.childCount}
            <TreeToggle {expanded} {controls} label={t(expanded ? "collapseSubtasks" : "expandSubtasks") + " · " + task.title}
                toggle={() => { expanded = !expanded; }} />
        {:else}
            <span class="tree-spacer" aria-hidden="true"></span>
        {/if}
        <div class="tree-item">{@render row(task)}</div>
        {#if task.childCount}<small title={t("subtasks")}>{task.childCount}</small>{/if}
    </div>
    {#if task.childCount}
        <div id={controls} class="tree-children" hidden={!expanded}>
            {#if expanded}
                <CollectionView page={children} loading={t("loading")} failed={t("failed")} empty={t("empty")}
                    next={children.next ? { label: t("more"), load: children.more } : undefined}>
                    {#snippet retry()}<Button variant="outline" onclick={children.retry}>{t("retry")}</Button>{/snippet}
                    <ListView items={children.items} keyOf={child => child.id} aria-label={t("subtasks") + " · " + task.title}>
                        {#snippet row(child)}
                            <TaskTreeBranch task={child} {client} {locale} {sort} {epoch} row={renderTask} />
                        {/snippet}
                    </ListView>
                </CollectionView>
            {/if}
        </div>
    {/if}
</ListItem>

{#snippet renderTask(item: Task)}{@render row(item)}{/snippet}

<style>
    .tree-row { display: flex; align-items: center; gap: var(--milo-space-1); min-inline-size: 0; border-block-end: var(--milo-border-width) solid var(--border); }
    .tree-item { flex: 1 1 0; min-inline-size: 0; }
    .tree-spacer { inline-size: var(--milo-sidebar-disclosure-size); flex: none; }
    .tree-children { padding-inline-start: clamp(0px, calc(100% - 12rem), var(--milo-sidebar-indent)); min-inline-size: 0; }
    small { color: var(--muted-foreground); padding-inline-end: var(--milo-space-2); }
</style>

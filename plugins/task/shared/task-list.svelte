<script lang="ts">
    import { untrack } from "svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import SearchInput from "@milo-platform/extension-ui/ui/search-input.svelte";
    import ListView from "@milo-platform/view/list-view.svelte";
    import ListItem from "@milo-platform/view/list-item.svelte";
    import Board from "@milo-platform/view/board.svelte";
    import PageStatus from "@milo-platform/view/page-status.svelte";
    import FilterBar from "@milo-platform/view/filter-bar.svelte";
    import ViewOptions from "@milo-platform/view/view-options.svelte";
    import ValueSelector from "@milo-platform/view/value-selector.svelte";
    import { paged } from "@milo-platform/view/paged.svelte";
    import { filters, statuses, priorities, type Filters, type Status, type Task, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource = "all", mobile = false, onTitle }: {
        client: TaskClient; locale: Locale; resource?: string; mobile?: boolean; onTitle?: (value: { en: string; ru: string }) => void;
    } = $props();
    let t = $derived(translator(locale));
    const query = $state<Filters>(untrack(() => ({ ...filters(), status: statuses.find((item) => item === resource) ?? "" })));
    let layout = $state<"list" | "board">("list");
    let projects = $state.raw<string[]>([]);
    let warning = $state(false);
    let acting = $state(false);
    const tasks = paged((after, signal) => client.list($state.snapshot(query), after, signal), "", (task: Task) => task.id);
    let statusOptions = $derived(statuses.map((value) => ({ value, label: t(value) })));
    let priorityOptions = $derived(priorities.map((value) => ({ value, label: t(value) })));

    $effect(() => {
        query.search; query.project; query.status; query.priority; query.sort;
        untrack(() => { tasks.invalidate(true); void tasks.refresh(); });
        return () => tasks.invalidate();
    });
    $effect(() => {
        let alive = true;
        void client.projects().then((items) => { if (alive) projects = items; }).catch(() => {});
        const label = statuses.find((item) => item === resource) ?? "title";
        onTitle?.({ en: translator("en")(label), ru: translator("ru")(label) });
        return () => { alive = false; };
    });

    async function run(operation: () => Promise<void>, refresh = false) {
        if (acting) return;
        acting = true;
        warning = false;
        try {
            await operation();
            if (refresh) await tasks.refresh();
        } catch { warning = true; }
        finally { acting = false; }
    }
    const change = (task: Task, next: Status) => void run(() => client.status(task, next), true);
</script>

<section class={["plugin-page plugin-stack", mobile && "plugin-mobile"]} aria-label={t("title")}>
    <div class="plugin-row">
        <Button variant="primary" onclick={() => run(() => client.create())}>{t("new")}</Button>
        <SearchInput value={query.search} label={t("search")} clearLabel={t("clear")} maxlength={192} change={(value) => { query.search = value; }} />
        <Button variant="ghost" disabled={tasks.loading} onclick={() => tasks.refresh()}>{t("refresh")}</Button>
    </div>
    <FilterBar label={t("search")}>
        <ValueSelector label={t("status")} value={query.status} change={(value) => { query.status = value; }}
            options={[{ value: "", label: t("all") }, ...statusOptions]} />
        <ValueSelector label={t("priority")} value={query.priority} change={(value) => { query.priority = value; }}
            options={[{ value: "", label: t("all") }, ...priorityOptions]} />
        {#if projects.length}
            <ValueSelector label={t("project")} value={query.project} change={(value) => { query.project = value; }}
                options={[{ value: "", label: t("all") }, ...projects.map((name) => ({ value: name, label: name }))]} />
        {/if}
    </FilterBar>
    <ViewOptions label={t("view")}>
        <ValueSelector label={t("view")} value={layout} change={(value) => { layout = value; }}
            options={[{ value: "list", label: t("list") }, { value: "board", label: t("board") }]} />
        <ValueSelector label={t("sort")} value={query.sort} change={(value) => { query.sort = value; }}
            options={[{ value: "title", label: t("name") }, { value: "due", label: t("due") }, { value: "priority", label: t("priority") }]} />
    </ViewOptions>
    {#if warning}<p role="alert">{t("actionFailed")}</p>{/if}
    <PageStatus page={tasks} loading={t("loading")} failed={t("failed")} empty={t("empty")}>
        {#snippet retry()}<Button onclick={() => tasks.refresh()}>{t("retry")}</Button>{/snippet}
    </PageStatus>
    {#if layout === "board" && tasks.items.length}
        <Board columns={statusOptions.filter(({ value }) => !query.status || query.status === value)}
            items={tasks.items} columnOf={(task) => task.status} keyOf={(task) => task.id} card={item} />
    {:else if tasks.items.length}
        <ListView items={tasks.items} keyOf={(task) => task.id} aria-label={t("title")}>
            {#snippet row(task)}
                <ListItem class="plugin-list-row">{@render item(task)}</ListItem>
            {/snippet}
        </ListView>
    {/if}
    {#if tasks.next}<Button disabled={tasks.loading} onclick={tasks.more}>{t("more")}</Button>{/if}
</section>
{#snippet item(task: Task)}
    <Button class="plugin-grow" variant="ghost" onclick={() => run(() => client.open(task.id))}>{task.title}</Button>
    <small>{[task.project, t(task.priority), task.due ? new Intl.DateTimeFormat(locale, { timeZone: "UTC" }).format(new Date(task.due)) : ""].filter(Boolean).join(" · ")}</small>
    <ValueSelector label={t("status")} value={task.status} options={statusOptions} disabled={acting} change={(status) => change(task, status)} />
{/snippet}

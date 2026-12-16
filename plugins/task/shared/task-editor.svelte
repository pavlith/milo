<script lang="ts">
    import LabelChips from "./label-chips.svelte";
    import { Input } from "@milo-platform/ui/input";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { SectionHeader } from "@milo-platform/ui/section";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { PageStatus } from "@milo-platform/view/page-status";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Button } from "@milo-platform/ui/button";
    import { FormField, FormRow, FormSection, ModalForm } from "@milo-platform/ui/form-field";
    import { ValueSelector } from "@milo-platform/view/filters";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { paged } from "@milo-platform/view/pagination";
    import { filters, newTask, priorities, builtinStatuses, statusLabel, taskResource, localDate, maxTaskLabels, type Label, type StatusDefinition, type Task, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource, mobile = false, onDirty, onTitle, onDataChanged, notify }: {
        client: TaskClient; locale: Locale; resource: string; mobile?: boolean;
        onDataChanged?: () => void; notify?: (ok: boolean) => void;
        onDirty: (value: boolean) => void; onTitle: (value: { en: string; ru: string }) => void;
    } = $props();
    let t = $derived(translator(locale));
    let task = $state<Task>();
    let original = $state("");
    let loading = $state(true);
    let failed = $state(false);
    let busy = $state(false);
    let warning = $state(false);
    let revision = 0;
    let confirm: ConfirmDialog;
    let discard = $state<ConfirmDialog>();
    let surface: HTMLElement;
    const children = paged(
        (after, signal) => client.list({ ...filters(), parent: task?.id ?? "" }, after, signal),
        "", (child: Task) => child.id
    );
    const snapshot = (value: Task) => JSON.stringify($state.snapshot(value));
    let dirty = $derived(!!task && snapshot(task) !== original);
    let labels = $state.raw<Label[]>([]);
    let definitions = $state.raw<StatusDefinition[]>(builtinStatuses);
    let statusOptions = $derived(definitions.map(({ id }) => ({ value: id, label: statusLabel(id, definitions, t) })));
    let priorityOptions = $derived(priorities.map((value) => ({ value, label: t(value) })));
    $effect(() => onDirty(dirty || busy));

    function assign(value: Task | undefined) {
        task = value;
        original = value ? snapshot(value) : "";
        if (value?.revision) {
            const title = Array.from(value.title).slice(0, 120).join("");
            onTitle({ en: title, ru: title });
        }
    }

    async function load() {
        const current = ++revision;
        loading = true;
        failed = false;
        warning = false;
        try {
            const ref = taskResource(resource);
            if (!ref) { assign(undefined); return; }
            const [stored, nextStatuses, nextLabels] = await Promise.all([client.get(ref.id), client.statusCatalog(), client.labelCatalog()]);
            if (current !== revision) return;
            definitions = nextStatuses;
            labels = nextLabels;
            let value = stored ?? undefined;
            if (!value && ref.fresh) {
                const parent = ref.parent ? await client.get(ref.parent) : undefined;
                if (current !== revision) return;
                const project = ref.projectId ? (await client.projectCatalog()).find(item => item.id === ref.projectId) : undefined;
                if (current !== revision) return;
                if (ref.projectId && !project) { assign(undefined); return; }
                value = newTask(ref.id, parent?.id, project?.name ?? parent?.project);
                if (ref.today) value.due = localDate();
            }
            assign(value);
            if (value?.revision) void children.refresh();
        } catch { if (current === revision) failed = true; }
        finally { if (current === revision) loading = false; }
    }
    $effect(() => {
        resource;
        void load();
        return () => { revision++; children.invalidate(true); };
    });

    async function save() {
        if (!task || busy) return;
        const value = $state.snapshot(task);
        const current = revision;
        busy = true;
        warning = false;
        try {
            await client.save(value);
            const saved = await client.get(value.id);
            if (current !== revision || !saved) return;
            assign(saved);
            onDataChanged?.();
            notify?.(true);
            void children.refresh();
        } catch {
            if (current === revision) {
                warning = true;
                notify?.(false);
            }
        }
        finally { if (current === revision) busy = false; }
    }
    async function remove() {
        if (!task || !task.revision || busy) return;
        const current = revision;
        busy = true;
        warning = false;
        try {
            await client.remove(task);
            if (current !== revision) return;
            assign(undefined);
            onDirty(false);
            onDataChanged?.();
        } finally { if (current === revision) busy = false; }
    }
    async function open(id: string, fresh = false) {
        try {
            if (fresh) await client.create(id);
            else await client.open(id);
        } catch { warning = true; }
    }
</script>

<section bind:this={surface} tabindex="-1" class={["plugin-page plugin-stack task-editor", mobile && "plugin-mobile"]} aria-label={t("task")}>
    {#if loading}<LoadingState message={t("loading")} />
    {:else if failed}
        <ErrorState message={t("failed")}>
            {#snippet retry()}<Button variant="outline" onclick={load}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {:else if !task}<EmptyState message={t("missing")} />
    {:else}
        {@const current = task}
        {#if warning}<ErrorState message={t("actionFailed")} />{/if}
        {#if mobile}
            <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); void save(); }}>
                <fieldset class="plugin-stack" disabled={busy}>
                    {@render fields(current)}
                </fieldset>
                <Toolbar aria-label={t("actions")}>
                    <Button type="submit" variant="primary" disabled={busy || (!dirty && !!current.revision)}>{t("save")}</Button>
                    {#if dirty && current.revision}<Button variant="outline" disabled={busy} onclick={load}>{t("discard")}</Button>{/if}
                    {#if current.revision}<Button variant="outline" disabled={busy} aria-haspopup="dialog" onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirm.show(event.currentTarget)}>{t("remove")}</Button>{/if}
                </Toolbar>
            </form>
        {:else}
            <ModalForm variant="editor" submit={(event) => { event.preventDefault(); void save(); }}
                saveLabel={t("save")} cancelLabel={t("discard")}
                cancel={dirty && current.revision ? (event) => discard?.show(event.currentTarget) : undefined}
                disabled={!dirty && !!current.revision} {busy}>
                <FormSection disabled={busy}>{@render fields(current)}</FormSection>
                {#snippet actions()}
                    {#if current.revision}<Button variant="outline" class="text-destructive" disabled={busy} aria-haspopup="dialog"
                        onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirm.show(event.currentTarget)}>{t("remove")}</Button>{/if}
                {/snippet}
            </ModalForm>
        {/if}
        {#if current.parent}<Button variant="ghost" onclick={() => open(current.parent)}>{t("parent")}</Button>{/if}
        {#if current.revision}
            <section class="plugin-stack" aria-label={t("subtasks")}>
                <SectionHeader title={t("subtasks")}>
                    {#snippet actions()}<Button variant="outline" onclick={() => open(current.id, true)}>{t("newChild")}</Button>{/snippet}
                </SectionHeader>
                <PageStatus page={children} loading={t("loading")} failed={t("failed")} empty={t("empty")}>
                    {#snippet retry()}<Button variant="outline" onclick={children.retry}>{t("retry")}</Button>{/snippet}
                </PageStatus>
                <ListView items={children.items} keyOf={(item) => item.id}>
                    {#snippet row(child)}
                        <ListItem class="plugin-list-row">
                            <Button variant="ghost" onclick={() => open(child.id)}>{child.title}</Button><small>{statusLabel(child.status, definitions, t)}</small>
                        </ListItem>
                    {/snippet}
                </ListView>
                {#if children.next}<Button variant="outline" disabled={children.loading} onclick={children.more}>{t("more")}</Button>{/if}
            </section>
        {/if}
    {/if}
    <ConfirmDialog bind:this={confirm} title={t("remove")} description={t("confirmRemove")}
        confirmLabel={t("remove")} cancelLabel={t("cancel")} errorMessage={t("actionFailed")}
        confirm={remove} destructive sheet={mobile} fallback={() => surface} />
    {#if !mobile}
        <ConfirmDialog bind:this={discard} title={t("discard")} description={t("discardConfirm")}
            confirmLabel={t("discard")} cancelLabel={t("cancel")} errorMessage={t("actionFailed")}
            confirm={load} destructive fallback={() => surface} />
    {/if}
</section>

{#snippet fields(current: Task)}
    <FormField label={t("name")} required>
        {#snippet children(field)}<Input {...field} type="text" maxlength={220} bind:value={current.title} />{/snippet}
    </FormField>
    {#if mobile}
        <Toolbar aria-label={t("task")}>{@render options()}</Toolbar>
    {:else}
        <FormRow>{@render options()}</FormRow>
    {/if}
    {#snippet options()}
        <ValueSelector label={t("status")} value={current.status} options={statusOptions} change={(value) => { current.status = value; }} />
        <ValueSelector label={t("priority")} value={current.priority} options={priorityOptions} change={(value) => { current.priority = value; }} />
        <FormField label={t("due")}>
        {#snippet children(field)}<Input {...field} type="date" bind:value={current.due} />{/snippet}
        </FormField>
    {/snippet}
    <FormField label={t("project")}>
        {#snippet children(field)}<Input {...field} type="text" maxlength={120} bind:value={current.project} />{/snippet}
    </FormField>
    {#if labels.length}
        <fieldset class="plugin-stack" disabled={busy}>
            <legend>{t("labels")}</legend>
            {#each labels as label (label.id)}
                <label>
                    <input type="checkbox" checked={current.labelIds.includes(label.id)}
                        disabled={!current.labelIds.includes(label.id) && current.labelIds.length >= maxTaskLabels}
                        onchange={(event) => { current.labelIds = event.currentTarget.checked
                            ? [...current.labelIds, label.id].sort() : current.labelIds.filter(id => id !== label.id); }} />
                    <LabelChips labels={[label]} />
                </label>
            {/each}
        </fieldset>
    {/if}
    <FormField label={t("notes")}>
        {#snippet children(field)}<Textarea {...field} maxlength={3800} rows={6} bind:value={current.notes}></Textarea>{/snippet}
    </FormField>
{/snippet}

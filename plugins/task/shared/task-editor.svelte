<script lang="ts">
    import { untrack } from "svelte";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { EntityBadge, EntityLink } from "@milo-platform/view/presentation";
    import { ContentHeader } from "@milo-platform/ui/section";
    import TaskRelations from "./task-relations.svelte";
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
    import { filters, newTask, priorities, builtinStatuses, statusLabel, taskResource, localDate, maxTaskLabels, type Project, type Label, type StatusDefinition, type Task, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource, mobile = false, onDirty, onTitle, onDataChanged, onExternalChange, onRefresh, notify }: {
        client: TaskClient; locale: Locale; resource: string; mobile?: boolean;
        onDataChanged?: () => void; onExternalChange?: (refresh: () => void) => () => void;
        onRefresh?: (refresh: () => Promise<void>) => () => void; notify?: (ok: boolean) => void;
        onDirty: (value: boolean) => void; onTitle: (value: { en: string; ru: string }) => void;
    } = $props();
    let t = $derived(translator(locale));
    let task = $state<Task>();
    let original = $state("");
    let loading = $state(true);
    let failed = $state(false);
    let busy = $state(false);
    let warning = $state(false);
    let saveFailed = $state(false);
    let revision = 0;
    let persistedID = "";
    let pendingExternal = false;
    let externalGeneration = 0;
    let conflict = $state(false);
    let externalFailed = $state(false);
    let parent = $state.raw<Task | null>();
    let projects = $state.raw<Project[]>([]);
    let labelSearch = $state("");
    let confirm: ConfirmDialog;
    let discard = $state<ConfirmDialog>();
    let surface: HTMLElement;
    const children = paged(
        (after, signal) => client.list({ ...filters(), parent: task?.id ?? "" }, after, signal),
        "", (child: Task) => child.id
    );
    // Derived child counts and catalog names must not mark a draft dirty.
    const snapshot = (value: Task) => JSON.stringify({ title: value.title, notes: value.notes,
        project: mobile ? value.project : value.projectId ?? "", status: value.status, priority: value.priority,
        due: value.due, labelIds: [...value.labelIds].sort() });
    let dirty = $derived(!!task && snapshot(task) !== original);
    let labels = $state.raw<Label[]>([]);
    let definitions = $state.raw<StatusDefinition[]>(builtinStatuses);
    let statusOptions = $derived(definitions.map(({ id }) => ({ value: id, label: statusLabel(id, definitions, t) })));
    let priorityOptions = $derived(priorities.map((value) => ({ value, label: t(value) })));
    const projectOptions = $derived([{ value: "", label: t("noProject") },
        ...projects.map(item => ({ value: item.id, label: item.name })),
        ...(task?.projectId && !projects.some(item => item.id === task?.projectId)
            ? [{ value: task.projectId, label: task.project || t("projectMissing") }] : [])]);
    const matchingLabels = $derived(labels.filter(label => label.name.toLocaleLowerCase(locale).includes(labelSearch.trim().toLocaleLowerCase(locale))));
    const selectedLabels = $derived(labels.filter(label => task?.labelIds.includes(label.id)));
    const updatedText = $derived(task?.updated ? new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }).format(new Date(task.updated)) : "");
    const valid = $derived(!!task?.title.trim());
    $effect(() => onDirty(dirty || busy));

    function assign(value: Task | undefined) {
        task = value;
        original = value ? snapshot(value) : "";
        if (value?.revision) {
            persistedID = value.id;
            const title = Array.from(value.title).slice(0, 120).join("");
            onTitle({ en: title, ru: title });
        }
    }

    async function load() {
        const current = ++revision;
        loading = true;
        failed = false;
        warning = false;
        saveFailed = false;
        conflict = false;
        externalFailed = false;
        parent = undefined;
        labelSearch = "";
        externalGeneration++;
        try {
            const ref = taskResource(resource);
            if (!ref) { assign(undefined); return; }
            const [stored, nextStatuses, nextLabels, nextProjects] = await Promise.all([client.get(ref.id), client.statusCatalog(), client.labelCatalog(), mobile ? Promise.resolve([] as Project[]) : client.projectCatalog()]);
            if (current !== revision) return;
            definitions = nextStatuses;
            labels = nextLabels;
            projects = nextProjects;
            let value = stored ?? undefined;
            if (!value && ref.fresh && persistedID !== ref.id) {
                const ancestor = ref.parent ? await client.get(ref.parent) : undefined;
                if (current !== revision) return;
                if (ref.parent && !ancestor) { assign(undefined); return; }
                const project = ref.projectId ? (mobile ? await client.projectCatalog() : nextProjects).find(item => item.id === ref.projectId) : undefined;
                if (current !== revision) return;
                if (ref.projectId && !project) { assign(undefined); return; }
                value = newTask(ref.id, ancestor?.id, project?.name ?? ancestor?.project);
                if (!mobile) value.projectId = project?.id ?? ancestor?.projectId ?? "";
                if (ref.today) value.due = localDate();
                parent = ancestor ?? null;
            } else if (value?.parent) {
                const ancestor = await client.get(value.parent);
                if (current !== revision) return;
                parent = ancestor;
            }
            assign(value);
            if (value?.revision) void children.refresh();
        } catch { if (current === revision) failed = true; }
        finally {
            if (current === revision) {
                loading = false;
                if (pendingExternal && !mobile) { pendingExternal = false; void refreshExternal(); }
            }
        }
    }
    $effect(() => {
        resource;
        untrack(() => { void load(); });
        return () => { revision++; externalGeneration++; children.invalidate(true); };
    });

    // The host broadcasts saved data, not drafts. Never overwrite local edits.
    async function refreshExternal() {
        if (mobile) return;
        if (loading || busy) { pendingExternal = true; return; }
        pendingExternal = false;
        const id = taskResource(resource)?.id;
        if (!id) return;
        const current = revision;
        const request = ++externalGeneration;
        try {
            const [latest, nextStatuses, nextLabels, nextProjects] = await Promise.all([
                client.get(id), client.statusCatalog(), client.labelCatalog(), client.projectCatalog(),
            ]);
            if (current !== revision || request !== externalGeneration || busy || loading) return;
            externalFailed = false;
            definitions = nextStatuses;
            labels = nextLabels;
            projects = nextProjects;
            if (task?.revision || latest) {
                if (dirty) {
                    conflict = !latest || latest.revision !== task?.revision;
                    if (!conflict && task && latest) task.childCount = latest.childCount;
                } else {
                    assign(latest ?? undefined);
                    conflict = false;
                    if (latest?.parent) {
                        const ancestor = await client.get(latest.parent);
                        if (current !== revision || request !== externalGeneration || busy || task?.id !== id) return;
                        parent = ancestor;
                    } else parent = null;
                }
            }
            if (task?.revision) void children.refresh();
        } catch { if (current === revision && request === externalGeneration) externalFailed = true; }
    }

    $effect(() => onExternalChange?.(() => { void refreshExternal(); }));
    $effect(() => onRefresh?.(async () => {
        if (dirty || busy) await refreshExternal();
        else await load();
    }));

    async function save() {
        if (!task || busy || conflict || !valid) return;
        const value = $state.snapshot(task);
        const current = revision;
        externalGeneration++;
        busy = true;
        saveFailed = false;
        try {
            await client.save(value, mobile ? undefined : value.projectId ?? "");
            const saved = await client.get(value.id);
            if (current !== revision) return;
            if (!saved) throw Error("Saved task unavailable");
            assign(saved);
            conflict = false;
            onDataChanged?.();
            notify?.(true);
            void children.refresh();
        } catch {
            if (current === revision) {
                saveFailed = true;
            }
        }
        finally {
            if (current === revision) {
                busy = false;
                if ((saveFailed || pendingExternal) && !mobile) void refreshExternal();
            }
        }
    }
    async function remove() {
        if (!task || !task.revision || busy || conflict) return;
        const current = revision;
        externalGeneration++;
        busy = true;
        warning = false;
        try {
            await client.remove(task);
            if (current !== revision) return;
            assign(undefined);
            onDirty(false);
            onDataChanged?.();
        } finally {
            if (current === revision) {
                busy = false;
                if (pendingExternal && !mobile) void refreshExternal();
            }
        }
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
        {#if !mobile && conflict}<ErrorState message={t("taskConflict")} />{/if}
        {#if !mobile && externalFailed}<ErrorState message={t("taskRefreshFailed")}>
            {#snippet retry()}<Button variant="outline" onclick={refreshExternal}>{t("retry")}</Button>{/snippet}
        </ErrorState>{/if}
        {#if warning || (mobile && saveFailed)}<ErrorState message={t("actionFailed")} />{/if}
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
                cancel={(dirty || conflict) && (current.revision || conflict) ? (event) => discard?.show(event.currentTarget) : undefined}
                feedback={saveFailed ? saveFeedback : undefined} disabled={conflict || !valid || (!dirty && !!current.revision)} {busy}>
                <ContentHeader label={t("task")} title={current.revision ? t("task") : t("new")}>
                    {#snippet summary()}
                        <div class="task-document-summary">
                            <EntityBadge label={statusLabel(current.status, definitions, t)} />
                            {#if dirty}<small>{t("unsavedChanges")}</small>{:else if updatedText}<small>{t("updated")} · {updatedText}</small>{/if}
                        </div>
                    {/snippet}
                </ContentHeader>
                <FormSection disabled={busy}>
                    <div class="task-document-grid">
                        <section class="task-document-body" aria-label={t("taskContent")}>
                            {#if current.parent}
                                <EntityLink disabled={busy} onclick={() => open(current.parent)}>{t("parent")} · {parent?.title ?? t("task")}</EntityLink>
                            {/if}
                            <FormField label={t("name")} required>
                                {#snippet children(field)}<Input {...field} class="task-document-title" type="text" maxlength={220} bind:value={current.title} />{/snippet}
                            </FormField>
                            <FormField label={t("notes")}>
                                {#snippet children(field)}<Textarea {...field} class="task-document-notes" maxlength={3800} rows={10} bind:value={current.notes}></Textarea>{/snippet}
                            </FormField>
                        </section>
                        <section class="task-document-properties" aria-label={t("properties")}>
                            <SectionHeader title={t("properties")} />
                            <ValueSelector label={t("status")} value={current.status} options={statusOptions} disabled={busy} change={value => { current.status = value; }} />
                            <ValueSelector label={t("priority")} value={current.priority} options={priorityOptions} disabled={busy} change={value => { current.priority = value; }} />
                            <ValueSelector label={t("project")} value={current.projectId ?? ""} options={projectOptions} disabled={busy}
                                change={value => { current.projectId = value; current.project = projects.find(item => item.id === value)?.name ?? ""; }} />
                            <FormField label={t("due")}>
                                {#snippet children(field)}<Input {...field} type="date" bind:value={current.due} />{/snippet}
                            </FormField>
                            <div class="task-label-picker">
                                <SectionHeader title={t("labels")} count={current.labelIds.length} />
                                <LabelChips labels={selectedLabels} />
                                {#if labels.length}
                                    <Input type="text" bind:value={labelSearch} placeholder={t("searchLabels")} aria-label={t("searchLabels")} disabled={busy} />
                                    <div class="task-label-options">
                                        {#each matchingLabels as label (label.id)}
                                            <label class="task-label-option">
                                                <Checkbox checked={current.labelIds.includes(label.id)} disabled={busy || (!current.labelIds.includes(label.id) && current.labelIds.length >= maxTaskLabels)}
                                                    onchange={event => { current.labelIds = event.currentTarget.checked ? [...current.labelIds, label.id].sort() : current.labelIds.filter(id => id !== label.id); }} />
                                                <LabelChips labels={[label]} />
                                            </label>
                                        {:else}<small>{t("noResults")}</small>{/each}
                                    </div>
                                {:else}<small>{t("noLabels")}</small>{/if}
                            </div>
                        </section>
                    </div>
                </FormSection>
                {#snippet actions()}
                    {#if current.revision}<Button variant="outline" class="text-destructive" disabled={busy || conflict} aria-haspopup="dialog"
                        onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirm.show(event.currentTarget)}>{t("remove")}</Button>{/if}
                {/snippet}
            </ModalForm>
        {/if}
        {#if mobile && current.parent}<Button variant="ghost" onclick={() => open(current.parent)}>{t("parent")}</Button>{/if}
        {#if current.revision}
            <section class="plugin-stack" aria-label={t("subtasks")}>
                <SectionHeader title={t("subtasks")} count={!mobile ? current.childCount : undefined}>
                    {#snippet actions()}<Button variant="outline" disabled={busy || conflict} onclick={() => open(current.id, true)}>{t("newChild")}</Button>{/snippet}
                </SectionHeader>
                <PageStatus page={children} loading={t("loading")} failed={t("failed")} empty={t("empty")}>
                    {#snippet retry()}<Button variant="outline" onclick={children.retry}>{t("retry")}</Button>{/snippet}
                </PageStatus>
                <ListView items={children.items} keyOf={(item) => item.id}>
                    {#snippet row(child)}
                        <ListItem class="plugin-list-row">
                            {#if mobile}
                                <Button variant="ghost" onclick={() => open(child.id)}>{child.title}</Button><small>{statusLabel(child.status, definitions, t)}</small>
                            {:else}
                                <EntityLink onclick={() => open(child.id)}>{child.title}</EntityLink>
                                <EntityBadge label={statusLabel(child.status, definitions, t)} />
                                <small>{t(child.priority)}</small>
                                {#if child.childCount}<small>{t("subtasks")}: {child.childCount}</small>{/if}
                            {/if}
                        </ListItem>
                    {/snippet}
                </ListView>
                {#if children.next}<Button variant="outline" disabled={children.loading} onclick={children.more}>{t("more")}</Button>{/if}
            </section>
            {#if !mobile}
                <TaskRelations {client} taskId={current.id} {locale} disabled={busy || dirty || conflict}
                    onChanged={onDataChanged} {onExternalChange} />
            {/if}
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
{#snippet saveFeedback()}
    <ErrorState message={t("taskSaveFailed")} />
{/snippet}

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

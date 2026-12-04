<script lang="ts">
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import AttributeEditor from "@milo-platform/view/attribute-editor.svelte";
    import ValueSelector from "@milo-platform/view/value-selector.svelte";
    import ListView from "@milo-platform/view/list-view.svelte";
    import ListItem from "@milo-platform/view/list-item.svelte";
    import { paged } from "@milo-platform/view/paged.svelte";
    import { filters, newTask, priorities, statuses, taskResource, type Task, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource, mobile = false, onDirty, onTitle }: {
        client: TaskClient; locale: Locale; resource: string; mobile?: boolean;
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
    let confirm: HTMLDialogElement;
    const children = paged(
        (after, signal) => client.list({ ...filters(), parent: task?.id ?? "" }, after, signal),
        "", (child: Task) => child.id
    );
    const snapshot = (value: Task) => JSON.stringify($state.snapshot(value));
    let dirty = $derived(!!task && snapshot(task) !== original);
    let statusOptions = $derived(statuses.map((value) => ({ value, label: t(value) })));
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
            const stored = await client.get(ref.id);
            if (current !== revision) return;
            let value = stored ?? undefined;
            if (!value && ref.fresh) {
                const parent = ref.parent ? await client.get(ref.parent) : undefined;
                if (current !== revision) return;
                value = newTask(ref.id, parent?.id, parent?.project);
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
            void children.refresh();
        } catch { if (current === revision) warning = true; }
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
        } catch { if (current === revision) warning = true; }
        finally { if (current === revision) busy = false; }
    }
    async function open(id: string, fresh = false) {
        try {
            if (fresh) await client.create(id);
            else await client.open(id);
        } catch { warning = true; }
    }
</script>

<section class={["plugin-page plugin-stack task-editor", mobile && "plugin-mobile"]} aria-label={t("task")}>
    {#if loading}<p role="status">{t("loading")}</p>
    {:else if failed}
        <p role="alert">{t("failed")}</p><Button onclick={load}>{t("retry")}</Button>
    {:else if !task}<p>{t("missing")}</p>
    {:else}
        {@const current = task}
        {#if warning}<p role="alert">{t("actionFailed")}</p>{/if}
        <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); void save(); }}>
            <fieldset class="plugin-stack" disabled={busy}>
                <AttributeEditor label={t("name")}>
                    {#snippet control()}<input type="text" required maxlength={220} bind:value={current.title} />{/snippet}
                </AttributeEditor>
                <div class="plugin-row">
                    <ValueSelector label={t("status")} value={current.status} options={statusOptions} change={(value) => { current.status = value; }} />
                    <ValueSelector label={t("priority")} value={current.priority} options={priorityOptions} change={(value) => { current.priority = value; }} />
                    <AttributeEditor label={t("due")}>
                        {#snippet control()}<input type="date" bind:value={current.due} />{/snippet}
                    </AttributeEditor>
                </div>
                <AttributeEditor label={t("project")}>
                    {#snippet control()}<input type="text" maxlength={120} bind:value={current.project} />{/snippet}
                </AttributeEditor>
                <AttributeEditor label={t("notes")}>
                    {#snippet control()}<textarea maxlength={3800} rows="6" bind:value={current.notes}></textarea>{/snippet}
                </AttributeEditor>
            </fieldset>
            <div class="plugin-row">
                <Button type="submit" variant="primary" disabled={busy || (!dirty && !!current.revision)}>{t("save")}</Button>
                {#if dirty && current.revision}<Button disabled={busy} onclick={load}>{t("discard")}</Button>{/if}
                {#if current.revision}<Button disabled={busy} onclick={() => confirm.showModal()}>{t("remove")}</Button>{/if}
            </div>
        </form>
        {#if current.parent}<Button variant="ghost" onclick={() => open(current.parent)}>{t("parent")}</Button>{/if}
        {#if current.revision}
            <section class="plugin-stack" aria-label={t("subtasks")}>
                <div class="plugin-row">
                    <strong>{t("subtasks")}</strong><Button onclick={() => open(current.id, true)}>{t("newChild")}</Button>
                </div>
                {#if children.failed}<p role="alert">{t("failed")}</p><Button onclick={() => children.refresh()}>{t("retry")}</Button>{/if}
                <ListView items={children.items} keyOf={(item) => item.id}>
                    {#snippet row(child)}
                        <ListItem class="plugin-list-row">
                            <Button variant="ghost" onclick={() => open(child.id)}>{child.title}</Button><small>{t(child.status)}</small>
                        </ListItem>
                    {/snippet}
                </ListView>
                {#if children.next}<Button disabled={children.loading} onclick={children.more}>{t("more")}</Button>{/if}
            </section>
        {/if}
    {/if}
    <dialog bind:this={confirm} class="plugin-dialog" aria-label={t("remove")}>
        <p>{t("confirmRemove")}</p>
        <div class="plugin-row">
            <Button onclick={() => { confirm.close(); void remove(); }}>{t("remove")}</Button>
            <Button onclick={() => confirm.close()}>{t("cancel")}</Button>
        </div>
    </dialog>
</section>

<script lang="ts">
    import { onMount } from "svelte";
    import { SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { ValueSelector } from "@milo-platform/view/filters";
    import { builtinStatus, statusCategories, statusLabel, type Project, type StatusCategory, type StatusDefinition, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, section, onChanged }: { client: TaskClient; locale: Locale; section?: string; onChanged?: () => void } = $props();
    const t = $derived(translator(locale));
    let projects = $state.raw<Project[]>([]);
    let definitions = $state.raw<StatusDefinition[]>([]);
    let ready = $state(false);
    let busy = $state(false);
    let failed = $state(false);
    let projectEdit = $state<Project>();
    let projectName = $state("");
    let projectRetry = $state<() => void>();
    let statusEdit = $state<StatusDefinition>();
    let statusName = $state("");
    let statusRetry = $state<() => void>();
    let category = $state<StatusCategory>("unstarted");
    let pending = $state<{ kind: "project"; value: Project } | { kind: "status"; value: StatusDefinition }>();
    let confirmation: ConfirmDialog;
    let projectInput = $state<HTMLInputElement | null>(null);
    let statusInput = $state<HTMLInputElement | null>(null);
    let alive = true;
    const categories = $derived(statusCategories.map(value => ({ value, label: t(value) })));

    async function refresh() {
        const [p, s] = await Promise.all([client.projectCatalog(), client.statusCatalog()]);
        if (alive) { projects = p; definitions = s; ready = true; }
    }
    async function run(operation?: () => Promise<void>, changed?: () => void, propagateWriteFailure = false) {
        if (busy) return;
        busy = true;
        failed = false;
        let committed = false;
        try {
            if (operation) {
                await operation();
                committed = true;
                if (alive) { changed?.(); onChanged?.(); }
            }
            await refresh();
        } catch (error) {
            if (propagateWriteFailure && !committed) throw error;
            if (alive) failed = true;
        }
        finally { if (alive) busy = false; }
    }
    onMount(() => { void run(); return () => { alive = false; }; });
    function clearProject() { projectEdit = undefined; projectName = ""; projectRetry = undefined; }
    function clearStatus() { statusEdit = undefined; statusName = ""; category = "unstarted"; statusRetry = undefined; }
    function saveProject() {
        const name = projectName.trim();
        if (!name) return;
        const current = projectEdit;
        const submit = () => {
            projectRetry = undefined;
            void run(() => current ? client.renameProject(current, name) : client.createProject(name), clearProject, true)
                .catch(() => { if (alive) projectRetry = submit; });
        };
        submit();
    }
    function saveStatus() {
        const name = statusName.trim();
        if (!name) return;
        const current = statusEdit;
        const nextCategory = category;
        const submit = () => {
            statusRetry = undefined;
            void run(() => current ? client.editStatus(current, name, nextCategory) : client.createStatus(name, nextCategory), clearStatus, true)
                .catch(() => { if (alive) statusRetry = submit; });
        };
        submit();
    }
    async function remove() {
        const current = pending;
        if (!current) return;
        await run(() => current.kind === "project" ? client.deleteProject(current.value) : client.deleteStatus(current.value), () => {
            if (current.kind === "project") projects = projects.filter(({ id }) => id !== current.value.id);
            else definitions = definitions.filter(({ id }) => id !== current.value.id);
            if (current.kind === "project" && projectEdit?.id === current.value.id) clearProject();
            if (current.kind === "status" && statusEdit?.id === current.value.id) clearStatus();
        }, true);
    }
</script>

<SettingsGroup title={t("projects")} description={t("catalogHelp")} focusOnMount={section === "projects"}>
    {#if failed}
        <ErrorState message={t("catalogFailed")}>
            {#snippet retry()}<Button variant="outline" disabled={busy} onclick={() => run()}>{t("refresh")}</Button>{/snippet}
        </ErrorState>
    {/if}
    {#if !ready && busy}<LoadingState message={t("loading")} />{/if}
    {#if ready}
        {#each projects as project (project.id)}
            <SettingsRow>
                {project.name}
                {#snippet actions()}
                    <Button variant="ghost" disabled={busy} onclick={() => { clearProject(); projectEdit = project; projectName = project.name; }}>{t("rename")}</Button>
                    <Button variant="ghost" disabled={busy} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => {
                        pending = { kind: "project", value: project }; confirmation.show(event.currentTarget);
                    }}>{t("deleteProject")}</Button>
                {/snippet}
            </SettingsRow>
        {/each}
        <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); saveProject(); }}>
            <label>
                {t(projectEdit ? "renameProject" : "newProject")}
                <Input type="text" bind:ref={projectInput} bind:value={projectName} maxlength={120} required disabled={busy}
                    oninput={() => { projectRetry = undefined; }} />
            </label>
            {#if projectRetry}{@render writeFeedback(projectRetry)}{/if}
            <div class="plugin-stack">
                <Button type="submit" variant="primary" disabled={busy || !projectName.trim()}>{t("save")}</Button>
                {#if projectEdit}<Button variant="outline" disabled={busy} onclick={clearProject}>{t("cancel")}</Button>{/if}
            </div>
        </form>
    {/if}
</SettingsGroup>
{#if ready}
    <SettingsGroup title={t("workflow")} focusOnMount={section === "workflow"}>
        {#each definitions as status (status.id)}
            <SettingsRow>
                <span>{statusLabel(status.id, definitions, t)}</span>
                <small> · {t(status.category)}</small>
                {#snippet actions()}
                    {#if builtinStatus(status.id)}
                        <small>{t("systemStatus")}</small>
                    {:else}
                        <Button variant="ghost" disabled={busy} onclick={() => { clearStatus(); statusEdit = status; statusName = status.name; category = status.category; }}>{t("editStatus")}</Button>
                        <Button variant="ghost" disabled={busy} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => {
                            pending = { kind: "status", value: status }; confirmation.show(event.currentTarget);
                        }}>{t("deleteStatus")}</Button>
                    {/if}
                {/snippet}
            </SettingsRow>
        {/each}
        <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); saveStatus(); }}>
            <label>
                {t(statusEdit ? "editStatus" : "newStatus")}
                <Input type="text" bind:ref={statusInput} bind:value={statusName} maxlength={120} required disabled={busy}
                    oninput={() => { statusRetry = undefined; }} />
            </label>
            <ValueSelector label={t("category")} value={category} options={categories}
                change={(value) => { category = value; statusRetry = undefined; }} disabled={busy} />
            {#if statusRetry}{@render writeFeedback(statusRetry)}{/if}
            <Button type="submit" variant="primary" disabled={busy || !statusName.trim()}>{t("save")}</Button>
            {#if statusEdit}<Button variant="outline" disabled={busy} onclick={clearStatus}>{t("cancel")}</Button>{/if}
        </form>
    </SettingsGroup>
{/if}
<ConfirmDialog bind:this={confirmation} title={t(pending?.kind === "status" ? "deleteStatus" : "deleteProject")}
    description={pending && t(pending.kind === "project" ? "deleteProjectConfirm" : "deleteStatusConfirm", pending.value.name)}
    confirmLabel={t(pending?.kind === "status" ? "deleteStatus" : "deleteProject")} cancelLabel={t("cancel")} errorMessage={t("catalogDeleteFailed")}
    confirm={remove} destructive fallback={() => (pending?.kind === "status" ? statusInput : projectInput) ?? undefined} />

{#snippet writeFeedback(retryWrite: () => void)}
    <ErrorState message={t("catalogSaveFailed")}>
        {#snippet retry()}<Button size="sm" variant="outline" disabled={busy} onclick={retryWrite}>{t("retry")}</Button>{/snippet}
    </ErrorState>
{/snippet}

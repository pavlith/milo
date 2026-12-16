<script lang="ts">
    import { onMount } from "svelte";
    import { SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ValueSelector } from "@milo-platform/view/filters";
    import { builtinStatus, statusCategories, statusLabel, type Project, type StatusCategory, type StatusDefinition, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, onChanged }: { client: TaskClient; locale: Locale; onChanged?: () => void } = $props();
    const t = $derived(translator(locale));
    let projects = $state.raw<Project[]>([]);
    let definitions = $state.raw<StatusDefinition[]>([]);
    let ready = $state(false);
    let busy = $state(false);
    let failed = $state(false);
    let projectEdit = $state<Project>();
    let projectName = $state("");
    let statusEdit = $state<StatusDefinition>();
    let statusName = $state("");
    let category = $state<StatusCategory>("unstarted");
    let pending = $state<{ kind: "project"; value: Project } | { kind: "status"; value: StatusDefinition }>();
    let alive = true;
    const categories = $derived(statusCategories.map(value => ({ value, label: t(value) })));

    async function refresh() {
        const [p, s] = await Promise.all([client.projectCatalog(), client.statusCatalog()]);
        if (alive) { projects = p; definitions = s; ready = true; }
    }
    async function run(operation?: () => Promise<void>, changed?: () => void) {
        if (busy) return;
        busy = true;
        failed = false;
        try {
            if (operation) {
                await operation();
                if (alive) { changed?.(); onChanged?.(); }
            }
            await refresh();
        } catch { if (alive) failed = true; }
        finally { if (alive) busy = false; }
    }
    onMount(() => { void run(); return () => { alive = false; }; });
    function clearProject() { projectEdit = undefined; projectName = ""; }
    function clearStatus() { statusEdit = undefined; statusName = ""; category = "unstarted"; }
    function saveProject() {
        const name = projectName.trim();
        if (!name) return;
        const current = projectEdit;
        void run(() => current ? client.renameProject(current, name) : client.createProject(name), clearProject);
    }
    function saveStatus() {
        const name = statusName.trim();
        if (!name) return;
        const current = statusEdit;
        void run(() => current ? client.editStatus(current, name, category) : client.createStatus(name, category), clearStatus);
    }
    function remove() {
        const current = pending;
        if (!current) return;
        void run(() => current.kind === "project" ? client.deleteProject(current.value) : client.deleteStatus(current.value), () => {
            pending = undefined;
            if (current.kind === "project" && projectEdit?.id === current.value.id) clearProject();
            if (current.kind === "status" && statusEdit?.id === current.value.id) clearStatus();
        });
    }
</script>

<SettingsGroup title={t("projects")} description={t("catalogHelp")}>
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
                    <Button variant="ghost" disabled={busy} onclick={() => { projectEdit = project; projectName = project.name; }}>{t("rename")}</Button>
                    <Button variant="ghost" disabled={busy} onclick={() => { pending = { kind: "project", value: project }; }}>{t("deleteProject")}</Button>
                {/snippet}
            </SettingsRow>
        {/each}
        <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); saveProject(); }}>
            <label>
                {t(projectEdit ? "renameProject" : "newProject")}
                <Input type="text" bind:value={projectName} maxlength={120} required disabled={busy} />
            </label>
            <div class="plugin-stack">
                <Button type="submit" variant="primary" disabled={busy || !projectName.trim()}>{t("save")}</Button>
                {#if projectEdit}<Button variant="outline" disabled={busy} onclick={clearProject}>{t("cancel")}</Button>{/if}
            </div>
        </form>
    {/if}
</SettingsGroup>
{#if ready}
    <SettingsGroup title={t("workflow")}>
        {#each definitions as status (status.id)}
            <SettingsRow>
                <span>{statusLabel(status.id, definitions, t)}</span>
                <small> · {t(status.category)}</small>
                {#snippet actions()}
                    {#if builtinStatus(status.id)}
                        <small>{t("systemStatus")}</small>
                    {:else}
                        <Button variant="ghost" disabled={busy} onclick={() => { statusEdit = status; statusName = status.name; category = status.category; }}>{t("editStatus")}</Button>
                        <Button variant="ghost" disabled={busy} onclick={() => { pending = { kind: "status", value: status }; }}>{t("deleteStatus")}</Button>
                    {/if}
                {/snippet}
            </SettingsRow>
        {/each}
        <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); saveStatus(); }}>
            <label>
                {t(statusEdit ? "editStatus" : "newStatus")}
                <Input type="text" bind:value={statusName} maxlength={120} required disabled={busy} />
            </label>
            <ValueSelector label={t("category")} value={category} options={categories} change={(value) => { category = value; }} disabled={busy} />
            <Button type="submit" variant="primary" disabled={busy || !statusName.trim()}>{t("save")}</Button>
            {#if statusEdit}<Button variant="outline" disabled={busy} onclick={clearStatus}>{t("cancel")}</Button>{/if}
        </form>
    </SettingsGroup>
{/if}
{#if pending}
    <SettingsGroup title={t("confirmCatalogDelete")} description={pending.value.name}>
        <Button variant="outline" disabled={busy} onclick={remove}>{t(pending.kind === "project" ? "deleteProject" : "deleteStatus")}</Button>
        <Button variant="outline" disabled={busy} onclick={() => { pending = undefined; }}>{t("cancel")}</Button>
    </SettingsGroup>
{/if}

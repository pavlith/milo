<script lang="ts">
    import { onMount } from "svelte";
    import { SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import { Input } from "@milo-platform/ui/input";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { ValueSelector } from "@milo-platform/view/filters";
    import { labelColors, type Label, type LabelColor, type TaskClient } from "./client";
    import { translator, type Locale } from "./i18n";
    import LabelChips from "./label-chips.svelte";

    let { client, locale, onChanged }: { client: TaskClient; locale: Locale; onChanged?: () => void } = $props();
    const t = $derived(translator(locale));
    let labels = $state.raw<Label[]>([]);
    let ready = $state(false);
    let busy = $state(false);
    let failed = $state(false);
    let editing = $state<Label>();
    let pending = $state<Label>();
    let confirmation: ConfirmDialog;
    let nameInput = $state<HTMLInputElement | null>(null);
    let name = $state("");
    let color = $state<LabelColor>("gray");
    let alive = true;
    const options = $derived(labelColors.map(value => ({ value, label: t(value) })));
    function clear() { editing = undefined; name = ""; color = "gray"; }
    async function run(operation?: () => Promise<void>, changed?: () => void, confirm = false) {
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
            const result = await client.labelCatalog();
            if (alive) { labels = result; ready = true; }
        } catch (error) {
            if (confirm && !committed) throw error;
            if (alive) failed = true;
        }
        finally { if (alive) busy = false; }
    }
    onMount(() => { void run(); return () => { alive = false; }; });
    function save() {
        const value = name.trim();
        const current = editing;
        if (value) void run(() => current ? client.editLabel(current, value, color) : client.createLabel(value, color), clear);
    }
    async function remove() {
        const current = pending;
        if (current) await run(() => client.deleteLabel(current), () => {
            labels = labels.filter(({ id }) => id !== current.id);
            if (editing?.id === current.id) clear();
        }, true);
    }
</script>

<SettingsGroup title={t("labels")} description={t("labelHelp")}>
    {#if failed}
        <ErrorState message={t("catalogFailed")}>
            {#snippet retry()}<Button variant="outline" disabled={busy} onclick={() => run()}>{t("refresh")}</Button>{/snippet}
        </ErrorState>
    {/if}
    {#if !ready && busy}<LoadingState message={t("loading")} />{/if}
    {#if ready}
        {#each labels as label (label.id)}
            <SettingsRow>
                <LabelChips labels={[label]} />
                {#snippet actions()}
                    <Button variant="ghost" disabled={busy} onclick={() => { editing = label; name = label.name; color = label.color; }}>{t("editLabel")}</Button>
                    <Button variant="ghost" disabled={busy} onclick={(event) => { pending = label; confirmation.show(event.currentTarget); }}>{t("deleteLabel")}</Button>
                {/snippet}
            </SettingsRow>
        {/each}
        <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); save(); }}>
            <label>{t(editing ? "editLabel" : "newLabel")}<Input type="text" bind:ref={nameInput} bind:value={name} maxlength={120} required disabled={busy} /></label>
            <ValueSelector label={t("labelColor")} value={color} {options} change={(value) => { color = value; }} disabled={busy} />
            <Button type="submit" variant="primary" disabled={busy || !name.trim()}>{t("save")}</Button>
            {#if editing}<Button variant="outline" disabled={busy} onclick={clear}>{t("cancel")}</Button>{/if}
        </form>
    {/if}
</SettingsGroup>
<ConfirmDialog bind:this={confirmation} title={t("deleteLabel")} description={pending && t("deleteLabelConfirm", pending.name)}
    confirmLabel={t("deleteLabel")} cancelLabel={t("cancel")} errorMessage={t("catalogDeleteFailed")}
    confirm={remove} destructive fallback={() => nameInput ?? undefined} />

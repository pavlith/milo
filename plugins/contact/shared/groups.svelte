<script lang="ts">
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import { Button } from "@milo-platform/ui/button";
    import { newID, type ContactClient, type Group } from "./client";
    import type { Translate } from "./i18n";
    let { client, groups, t, refresh, open, mobile = false }: {
        client: ContactClient; groups: readonly Group[]; t: Translate; refresh: () => void; open: (id: string) => void; mobile?: boolean;
    } = $props();
    let deletion = $state<Group>();
    let confirm: ConfirmDialog;
    let surface: HTMLDivElement;
    let editing = $state<Group>();
    let error = $state(false);
    let busy = $state(false);
    async function update(operation: () => Promise<void>) {
        if (busy) return;
        busy = true;
        error = false;
        try {
            await operation();
            editing = undefined;
            refresh();
        } catch { error = true; }
        finally { busy = false; }
    }
    async function removeGroup() {
        if (!deletion || busy) return;
        const group = deletion;
        busy = true;
        try {
            await client.deleteGroup(group);
            deletion = undefined;
            if (editing?.id === group.id) editing = undefined;
            refresh();
        } finally { busy = false; }
    }
</script>

<div class="plugin-stack" bind:this={surface} tabindex="-1">
    <Toolbar aria-label={t("groups")}><Button variant="outline" disabled={busy} onclick={() => { editing = { id: newID(), revision: 0, name: "" }; }}>{t("newGroup")}</Button></Toolbar>
    {#if editing}
        {@const current = editing}
        <form class="plugin-row" onsubmit={(event) => {
            event.preventDefault();
            if (editing) void update(() => client.saveGroup($state.snapshot(editing!)));
        }}>
            <FormField label={t("groupName")} required disabled={busy} horizontal>
                {#snippet children(control)}<Input {...control} maxlength={120} bind:value={current.name} />{/snippet}
            </FormField>
            <Button variant="outline" type="submit" disabled={busy}>{t("saveGroup")}</Button>
            <Button variant="outline" disabled={busy} onclick={() => { editing = undefined; }}>{t("cancel")}</Button>
        </form>
    {/if}
    {#if error}<ErrorState message={t("actionFailed")} />{/if}
    {#if !groups.length}<EmptyState message={t("empty")} />{/if}
    <ListView items={groups} keyOf={(group) => group.id} aria-label={t("groups")}>
        {#snippet row(group)}
            <ListItem class="plugin-list-row">
                <NavigationItem class="plugin-grow" label={group.name} onclick={() => open(group.id)} />
                <Button variant="ghost" disabled={busy} onclick={() => { editing = { ...group }; }}>{t("edit")}</Button>
                <Button variant="ghost" disabled={busy} aria-haspopup="dialog" onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => {
                    deletion = group;
                    confirm.show(event.currentTarget);
                }}>{t("deleteGroup")}</Button>
            </ListItem>
        {/snippet}
    </ListView>
    <ConfirmDialog bind:this={confirm} title={t("deleteGroup")} description={deletion ? t("confirmGroup") + " · " + deletion.name : undefined}
        confirmLabel={t("deleteGroup")} cancelLabel={t("cancel")} errorMessage={t("actionFailed")}
        confirm={removeGroup} destructive sheet={mobile} fallback={() => surface} />
</div>

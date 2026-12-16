<script lang="ts">
    import { tick } from "svelte";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import { Button } from "@milo-platform/ui/button";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import PlusIcon from "@lucide/svelte/icons/plus";
    import TrashIcon from "@lucide/svelte/icons/trash-2";
    import { newID, type ContactClient, type Group } from "./client";
    import GroupForm from "./group-form.svelte";
    import type { Translate } from "./i18n";
    let { client, groups, t, refresh, open, onGroupRemoved, mobile = false }: {
        client: ContactClient; groups: readonly Group[]; t: Translate; refresh: () => void; open: (id: string) => void; mobile?: boolean;
        onGroupRemoved?: (id: string) => Promise<boolean>;
    } = $props();
    let deletion = $state<Group>();
    let confirm: ConfirmDialog;
    let surface: HTMLDivElement;
    let editing = $state<Group>();
    let busy = $state(false);
    let failed = $state(false);
    let formOrigin: HTMLElement | undefined;

    function edit(group: Group, origin: HTMLElement) {
        if (!mobile) {
            failed = false;
            void client.editGroup(group.id).catch(() => { failed = true; });
            return;
        }
        formOrigin = origin;
        editing = group;
    }

    async function closeForm() {
        editing = undefined;
        await tick();
        formOrigin?.focus();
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
            if (onGroupRemoved) {
                try { failed = !await onGroupRemoved(group.id); }
                catch { failed = true; }
            }
        } finally { busy = false; }
    }
</script>

<div class="plugin-stack" bind:this={surface} tabindex="-1">
    {#if mobile}
    <Toolbar aria-label={t("groups")}>
        <Button variant="primary" disabled={busy || !!editing}
            onclick={(event: MouseEvent & { currentTarget: HTMLElement }) =>
                edit({ id: newID(), revision: 0, name: "" }, event.currentTarget)}>
            <PlusIcon aria-hidden="true" />{t("newGroup")}
        </Button>
    </Toolbar>
    {/if}
    {#if failed}<ErrorState message={t("actionFailed")} />{/if}
    {#if editing}
        <GroupForm {client} {t} group={editing} saved={() => { void closeForm(); refresh(); }} cancel={closeForm} />
    {/if}
    {#if !groups.length && !editing}
        <EmptyState class="contact-empty" message={t("emptyGroups")}>
            {#snippet icon()}<FolderIcon aria-hidden="true" />{/snippet}
        </EmptyState>
    {/if}
    <ListView items={groups} keyOf={(group) => group.id} aria-label={t("groups")}>
        {#snippet row(group)}
            <ListItem class="contact-group-row">
                <NavigationItem label={group.name} onclick={() => open(group.id)}>
                    {#snippet icon()}<FolderIcon aria-hidden="true" />{/snippet}
                </NavigationItem>
                <Button variant="ghost" size="icon" aria-label={t("edit") + " · " + group.name} title={t("edit")} disabled={busy || !!editing}
                    onclick={(event: MouseEvent & { currentTarget: HTMLElement }) =>
                        edit({ ...group }, event.currentTarget)}><PencilIcon aria-hidden="true" /></Button>
                <Button variant="ghost" size="icon" aria-label={t("deleteGroup") + " · " + group.name} title={t("deleteGroup")}
                    disabled={busy || !!editing} aria-haspopup="dialog" onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => {
                    deletion = group;
                    confirm.show(event.currentTarget);
                }}><TrashIcon aria-hidden="true" /></Button>
            </ListItem>
        {/snippet}
    </ListView>
    <ConfirmDialog bind:this={confirm} title={t("deleteGroup")} description={deletion ? (mobile ? t("confirmGroup") + " · " + deletion.name : t("confirmNamedGroup", deletion.name)) : undefined}
        confirmLabel={t("deleteGroup")} cancelLabel={t("cancel")} errorMessage={t("actionFailed")}
        confirm={removeGroup} destructive sheet={mobile} fallback={() => surface} />
</div>

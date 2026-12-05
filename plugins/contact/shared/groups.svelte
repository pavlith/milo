<script lang="ts">
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import { Button } from "@milo-platform/ui/button";
    import { newID, type ContactClient, type Group } from "./client";
    import type { Translate } from "./i18n";
    let { client, groups, t, refresh, open }: {
        client: ContactClient; groups: readonly Group[]; t: Translate; refresh: () => void; open: (id: string) => void;
    } = $props();
    let deletion = $state<Group>();
    let editing = $state<Group>();
    let error = $state(false);
    let busy = $state(false);
    async function update(operation: () => Promise<void>) {
        busy = true;
        error = false;
        try {
            await operation();
            editing = undefined;
            refresh();
        } catch { error = true; }
        finally { busy = false; }
    }
</script>

<div class="plugin-stack">
    <Button variant="outline" onclick={() => { editing = { id: newID(), revision: 0, name: "" }; }}>{t("newGroup")}</Button>
    {#if editing}
        <form class="plugin-row" onsubmit={(event) => {
            event.preventDefault();
            if (editing) void update(() => client.saveGroup($state.snapshot(editing!)));
        }}>
            <label>{t("groupName")}<input required maxlength="120" bind:value={editing.name} /></label>
            <Button variant="outline" type="submit" disabled={busy}>{t("saveGroup")}</Button>
            <Button variant="outline" disabled={busy} onclick={() => { editing = undefined; }}>{t("cancel")}</Button>
        </form>
    {/if}
    {#if deletion}
        <p>{t("confirmGroup")} · {deletion.name}</p>
        <div class="plugin-row">
            <Button variant="outline" disabled={busy} onclick={() => {
                const group = deletion;
                if (group) void update(async () => { await client.deleteGroup(group); deletion = undefined; });
            }}>{t("deleteGroup")}</Button>
            <Button variant="outline" onclick={() => { deletion = undefined; }}>{t("cancel")}</Button>
        </div>
    {/if}
    {#if error}<p role="alert">{t("actionFailed")}</p>{/if}
    <ul class="plugin-stack">
        {#each groups as group (group.id)}
            <li class="plugin-row">
                <NavigationItem class="plugin-grow" label={group.name} onclick={() => open(group.id)} />
                <Button variant="ghost" disabled={busy} onclick={() => { editing = { ...group }; }}>{t("edit")}</Button>
                <Button variant="ghost" disabled={busy} onclick={() => {
                    deletion = group;
                }}>{t("deleteGroup")}</Button>
            </li>
        {/each}
    </ul>
</div>

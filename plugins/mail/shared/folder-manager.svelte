<script lang="ts">
    import { untrack } from "svelte";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Select } from "@milo-platform/ui/select";
    import { Button } from "@milo-platform/ui/button";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import type { Folder, MailClient } from "./client";
    import { jobLabel, type Translate } from "./i18n";
    import { observeStatus } from "./status.svelte";

    let {client, account, t, folders, onChanged}: {
        client: MailClient; account: string; t: Translate; folders: readonly Folder[]; onChanged: () => void;
    } = $props();

    type Command = "create" | "rename" | "delete" | "subscribe" | "unsubscribe";
    let operation = $state<Command>("create");
    let folderID = $state("");
    let name = $state("");
    let confirm = $state("");
    let target = $derived(folders.find(folder => folder.id === folderID));
    let choices = $derived(folders.filter(folder => folder.remote &&
        ((operation === "rename" || operation === "delete") ?
            !folder.role && !folders.some(other => !!folder.delimiter && other.name.startsWith(folder.name + folder.delimiter)) : true)));
    let delimiter = $derived(target?.delimiter ?? folders.find(folder => folder.role === "inbox")?.delimiter);
    const job = observeStatus(untrack(() => client), () => onChanged());
    let own = $derived(job.current?.kind === "folder" && job.current.id === job.lastStarted ? job.current : undefined);
    let validName = $derived(!!name.trim() && name === name.trim() && new TextEncoder().encode(name).length <= 512 && !/[\x00-\x1f\x7f*%]/.test(name));
    let valid = $derived(operation === "create" ? validName :
        !!target && choices.some(folder => folder.id === target?.id) &&
        (operation === "rename" ? validName && name !== target.name : operation === "delete" ? confirm === target.name : true));

    function selectOperation(value: Command) {
        operation = value;
        folderID = "";
        name = "";
        confirm = "";
    }
    function selectFolder(id: string) {
        folderID = id;
        name = operation === "rename" ? folders.find(folder => folder.id === id)?.name ?? "" : "";
        confirm = "";
    }
    async function submit(event: SubmitEvent) {
        event.preventDefault();
        if (!valid || job.busy || job.unavailable) return;
        const args: Record<string,string> = {account, operation};
        if (operation !== "create") args.folderId = folderID;
        if (operation === "create" || operation === "rename") args.name = name;
        if (operation === "delete") args.confirm = confirm;
        await job.start("folder",args);
    }
</script>

<form class="mail-stack milo-form" onsubmit={submit}>
    <FormField label={t("folderOperation")}>
        {#snippet children(control)}
            <Select {...control} value={operation} disabled={job.busy} onchange={event => selectOperation(event.currentTarget.value as Command)}>
                <option value="create">{t("folderCreate")}</option>
                <option value="rename">{t("folderRename")}</option>
                <option value="delete">{t("folderDelete")}</option>
                <option value="subscribe">{t("folderSubscribe")}</option>
                <option value="unsubscribe">{t("folderUnsubscribe")}</option>
            </Select>
        {/snippet}
    </FormField>
    {#if operation !== "create"}
        <FormField label={t("folder")}>
            {#snippet children(control)}
                <Select {...control} value={folderID} disabled={job.busy} onchange={event => selectFolder(event.currentTarget.value)}>
                    <option value="">{t("folderChoose")}</option>
                    {#each choices as folder (folder.id)}
                        <option value={folder.id}>{folder.name}{folder.subscribed === true ? " · " + t("folderSubscribed") : folder.subscribed === false ? " · " + t("folderUnsubscribed") : ""}</option>
                    {/each}
                </Select>
            {/snippet}
        </FormField>
    {/if}
    {#if operation === "create" || operation === "rename"}
        <FormField label={t("folderName")} required>
            {#snippet children(control)}<input {...control} bind:value={name} maxlength="512" disabled={job.busy} />{/snippet}
        </FormField>
        {#if delimiter}<p class="mail-muted">{t("folderDelimiter")} {delimiter}</p>{/if}
    {:else if operation === "delete" && target}
        <p class="mail-muted">{t("folderDeleteWarning")}</p>
        <FormField label={t("folderConfirmName")} required>
            {#snippet children(control)}<input {...control} bind:value={confirm} maxlength="512" placeholder={target.name} disabled={job.busy} />{/snippet}
        </FormField>
    {/if}
    <Button variant="outline" type="submit" disabled={!valid || job.busy || job.unavailable}>{t(operation === "create" ? "folderCreate" : operation === "rename" ? "folderRename" : operation === "delete" ? "folderDelete" : operation === "subscribe" ? "folderSubscribe" : "folderUnsubscribe")}</Button>
    {#if job.rejected === "folder"}
        <InlineStatus tone="error" message={t("folderOperationFailed")} />
    {:else if own}
        <InlineStatus tone={own.state === "failed" ? "error" : "muted"} message={t(jobLabel(own))} />
    {/if}
</form>

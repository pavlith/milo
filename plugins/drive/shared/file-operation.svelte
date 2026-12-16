<script lang="ts">
    import * as Dialog from "@milo-platform/ui/dialog";
    import { Button } from "@milo-platform/ui/button";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import ModalBody from "@milo-platform/ui/modal-body";
    import ModalFooter from "@milo-platform/ui/modal-footer";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { Input } from "@milo-platform/ui/input";
    import { onDestroy } from "svelte";
    import FolderPicker from "./folder-picker.svelte";
    import type { Entry } from "./client";
    import { DriveError, rootFor, cloudRoot, type Bridge, type DesktopClient, type Operation } from "./desktop-client";
    import { errorLabel } from "./desktop-presentation";
    import type { Key, Translate } from "./i18n";

    let { bridge, client, t, confirmTrash = true }: {
        bridge: Bridge; client: DesktopClient; t: Translate; confirmTrash?: boolean;
    } = $props();
    let operation = $state<Operation>("mkdir");
    let entries = $state.raw<Entry[]>([]);
    let parent = $state("root");
    let destination = $state("root");
    let destinationRoot = $state("root");
    const crossCopyAllowed = $derived(operation === "copy" && entries.length > 0 && entries.every(item =>
        !item.trashed && (item.kind === "folder" || (item.kind === "file" && item.size >= 0 && item.size <= 16 * 1024 * 1024))));
    const crossMoveAllowed = $derived(operation === "move" && entries.length > 0 && entries.every(item =>
        rootFor(item.id) === "root" && item.kind === "file" && !item.trashed && item.revision > 0 && item.size >= 0 && item.size <= 16 * 1024 * 1024));
    const crossCopy = $derived(rootFor(destination) !== rootFor(entries[0]?.id ?? parent));
    let name = $state("");
    let open = $state(false);
    let busy = $state(false);
    let failed = $state("");
    let link = $state("");
    let confirm: ConfirmDialog;
    const lifetime = new AbortController();
    const titles: Record<Operation, Key> = {
        mkdir: "newFolder", rename: "rename", copy: "copy", move: "move", restore: "restoreTrash",
        publish: "publish", unpublish: "unpublish", trash: "moveToTrash",
    };
    let chooseFolder = $derived(operation === "move" || operation === "copy");
    let enterName = $derived(operation === "mkdir" || operation === "rename");

    onDestroy(() => lifetime.abort());

    export function show(op: Operation, items: Entry[], folder?: string, origin?: HTMLElement) {
        if (busy) return;
        operation = op;
        entries = items;
        parent = folder ?? items[0]?.parent ?? "root";
        destination = folder ?? rootFor(items[0]?.id ?? parent);
        destinationRoot = rootFor(destination);
        name = items[0]?.name ?? "";
        failed = "";
        link = op === "publish" ? items[0]?.publicURL ?? "" : "";
        if ((op === "trash" && confirmTrash) || op === "unpublish") confirm.show(origin);
        else if (op === "trash" || op === "restore") void apply().catch(() => { open = true; });
        else open = true;
    }

    async function apply() {
        if (busy) return;
        busy = true;
        failed = "";
        try {
            if (chooseFolder && crossCopy) {
                if (!crossCopyAllowed && !crossMoveAllowed) throw new DriveError("unsupported");
                await client.copyBetween(entries, destination, operation === "move" ? "move" : "copy");
                open = false;
                return;
            }
            const id = await client.startOperation(operation, operation === "mkdir" ? [] : entries,
                chooseFolder ? destination : operation === "mkdir" ? parent : undefined, enterName ? name.trim() : undefined);
            for (let count = 0; count < 610; count++) {
                lifetime.signal.throwIfAborted();
                const result = await client.operationStatus(id, lifetime.signal);
                if (result.done) {
                    if (result.error) throw new DriveError(result.error);
                    if (result.entry?.publicURL) link = result.entry.publicURL;
                    if (!link) open = false;
                    return;
                }
                await new Promise((resolve) => setTimeout(resolve, 500));
            }
            throw new DriveError("network");
        } catch (error) {
            failed = errorLabel(error, t);
            throw error;
        } finally {
            busy = false;
            if (!lifetime.signal.aborted) bridge.dataChanged();
        }
    }
</script>

{#snippet feedback()}
    <InlineStatus tone="error" message={failed} />
{/snippet}

<ConfirmDialog bind:this={confirm} title={t(titles[operation])} confirmLabel={t(titles[operation])}
    description={t(operation === "unpublish" ? "confirmUnpublish" : "confirmTrashMessage")}
    cancelLabel={t("cancel")} errorMessage={failed || t("actionFailed")} confirm={apply} destructive />
<Dialog.Root bind:open>
    <ModalDialog title={t(titles[operation])} closeLabel={t("cancel")}
        requestClose={() => { if (!busy) open = false; }}
        onEscapeKeydown={(event) => { if (busy) event.preventDefault(); }}
        onInteractOutside={(event) => { if (busy) event.preventDefault(); }}>
        {#if chooseFolder}<Dialog.Description class="sr-only">{t("folderSelection")}</Dialog.Description>{/if}
        {#if link}
            <ModalBody>
            <FormField label={t("publicLink")}>
                {#snippet children(control)}<Input {...control} readonly value={link} onclick={(event) => event.currentTarget.select()} />{/snippet}
            </FormField>
            {#if failed}{@render feedback()}{/if}
            </ModalBody>
            <ModalFooter>
                <Button variant="outline" onclick={() => { open = false; }}>{t("cancel")}</Button>
                <Button onclick={() => client.openLink(entries[0].id).catch((error) => { failed = errorLabel(error, t); })}>{t("openLink")}</Button>
            </ModalFooter>
        {:else}
            <ModalForm feedback={failed ? feedback : undefined} cancel={() => { open = false; }}
                submit={(event) => { event.preventDefault(); void apply().catch(() => {}); }}
                saveLabel={t(enterName ? "save" : titles[operation])} cancelLabel={t("cancel")}
                disabled={busy || (enterName && !name.trim())} {busy}>
                {#if enterName}
                    <FormField label={t("name")} required disabled={busy}>
                        {#snippet children(control)}<Input {...control} maxlength={240} bind:value={name} />{/snippet}
                    </FormField>
                {:else if chooseFolder}
                    {#if crossCopyAllowed || crossMoveAllowed}
                        <div class="plugin-row">
                            <Button variant={destinationRoot === "root" ? "primary" : "outline"} disabled={busy}
                                onclick={() => { destinationRoot = "root"; destination = "root"; }}>{t("localFiles")}</Button>
                            <Button variant={destinationRoot === cloudRoot ? "primary" : "outline"} disabled={busy}
                                onclick={() => { destinationRoot = cloudRoot; destination = cloudRoot; }}>{t("yandex")}</Button>
                        </div>
                    {/if}
                    {#if crossCopy}<InlineStatus message={t(operation === "move" ? "crossMoveInfo" : "crossCopyInfo")} />{/if}
                    {#key destinationRoot}
                        <FolderPicker root={destinationRoot} {client} {t} bind:value={destination} />
                    {/key}
                {/if}
            </ModalForm>
        {/if}
    </ModalDialog>
</Dialog.Root>

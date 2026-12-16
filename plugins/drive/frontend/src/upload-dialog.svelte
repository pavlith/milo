<script lang="ts">
    import { onMount } from "svelte";
    import ModalBody from "@milo-platform/ui/modal-body";
    import ModalFooter from "@milo-platform/ui/modal-footer";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import FolderPicker from "../../shared/folder-picker.svelte";
    import { cloudRoot, type Bridge, type DesktopClient } from "../../shared/desktop-client";
    import { errorLabel } from "../../shared/desktop-presentation";
    import { translator, type Locale } from "../../shared/i18n";

    let { bridge, client, locale }: { bridge: Bridge; client: DesktopClient; locale: Locale } = $props();
    let t = $derived(translator(locale));
    let root = $state("root");
    let destination = $state("root");
    let busy = $state(false);
    let failed = $state("");
    let connected = $state(false);
    onMount(() => {
        const scope = new AbortController();
        void client.account(scope.signal).then(status => { if (!scope.signal.aborted) connected = status.status === "connected"; }).catch(() => {});
        return () => scope.abort();
    });

    async function upload() {
        if (busy) return;
        busy = true;
        failed = "";
        bridge.setDialogStatus(false, true);
        try {
            await client.beginTransfer("uploadFiles", destination);
            bridge.completeDialog();
        } catch (error) {
            failed = errorLabel(error, t);
        } finally {
            busy = false;
            bridge.setDialogStatus(false, false);
        }
    }
</script>

<ModalBody>
<div class="plugin-stack">
    <p>{t("chooseFilesInfo")}</p>
    <div class="plugin-row">
        <Button variant={root === "root" ? "primary" : "outline"} disabled={busy}
            onclick={() => { root = "root"; destination = root; }}>{t("localFiles")}</Button>
        {#if connected}<Button variant={root === cloudRoot ? "primary" : "outline"} disabled={busy}
            onclick={() => { root = cloudRoot; destination = root; }}>{t("yandex")}</Button>{/if}
    </div>
    {#key root}
        <FolderPicker {root} {client} {t} bind:value={destination} />
    {/key}
    {#if failed}<ErrorState message={failed} />{/if}
</div>
</ModalBody>
<ModalFooter>
    <Button variant="outline" disabled={busy} onclick={bridge.requestDialogClose}>{t("cancel")}</Button>
    <Button disabled={busy} onclick={upload}>{t("chooseFiles")}</Button>
</ModalFooter>

<script lang="ts">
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

<section class="plugin-page plugin-stack" aria-label={t("uploadFiles")}>
    <p>{t("chooseFilesInfo")}</p>
    <div class="plugin-row">
        <Button variant={root === "root" ? "primary" : "outline"} disabled={busy}
            onclick={() => { root = "root"; destination = root; }}>{t("localFiles")}</Button>
        <Button variant={root === cloudRoot ? "primary" : "outline"} disabled={busy}
            onclick={() => { root = cloudRoot; destination = root; }}>{t("yandex")}</Button>
    </div>
    {#key root}
        <FolderPicker {root} {client} {t} bind:value={destination} />
    {/key}
    {#if failed}<ErrorState message={failed} />{/if}
    <div class="plugin-row">
        <Button disabled={busy} onclick={upload}>{t("chooseFiles")}</Button>
        <Button variant="outline" disabled={busy} onclick={bridge.requestDialogClose}>{t("cancel")}</Button>
    </div>
</section>

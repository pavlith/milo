<script lang="ts">
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { Button } from "@milo-platform/ui/button";
    import { validResourceID } from "@milo-platform/plugin-ui/workspace";
    import Directory from "./directory.svelte";
    import FileView from "./file-view.svelte";
    import type { ColumnStorage } from "@milo-platform/view/table";
    import type { DriveClient, Entry } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource = "root", mobile = false, onTitle, onDataChanged, columnStorage, saveCopy, shareCopy }: {
        client: DriveClient; locale: Locale; resource?: string; mobile?: boolean;
        onTitle?: (value: { en: string; ru: string }) => void;
        columnStorage?: ColumnStorage;
        onDataChanged?: (refresh: () => void) => () => void;
        saveCopy?: import("svelte").ComponentProps<typeof FileView>["saveCopy"];
        shareCopy?: import("svelte").ComponentProps<typeof FileView>["shareCopy"];
    } = $props();
    let t = $derived(translator(locale));
    let entry = $state.raw<Entry>();
    let failed = $state(false);
    let revision = 0;

    async function load(id: string) {
        const request = ++revision;
        failed = false;
        try {
            const next = await client.entry(id);
            if (request !== revision) return;
            entry = next;
            const title = Array.from(next.name).slice(0, 120).join("");
            onTitle?.({ en: title, ru: title });
        } catch {
            if (request === revision) { entry = undefined; failed = true; }
        }
    }
    $effect(() => {
        const id = resource;
        if (validResourceID(id)) void load(id);
        return () => { revision++; };
    });
</script>

{#if resource === "root" || resource === "trash" || entry?.kind === "folder"}
    <Directory {client} {locale} {resource} {mobile} {onTitle} {onDataChanged} {columnStorage} />
{:else if entry?.kind === "file"}
    <FileView {client} {locale} {entry} {mobile} {saveCopy} {shareCopy} reload={() => load(resource)} />
{:else if failed || !validResourceID(resource)}
    <div class="plugin-page plugin-stack"><ErrorState message={t("failed")} />
        <Button variant="outline" onclick={() => load(resource)}>{t("retry")}</Button>
        <Button variant="outline" onclick={() => client.open("root")}>{t("home")}</Button>
    </div>
{:else}
    <LoadingState class="plugin-page" message={t("loading")} />
{/if}

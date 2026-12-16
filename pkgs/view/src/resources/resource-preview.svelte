<script lang="ts">
    import { untrack } from "svelte";
    import Info from "@lucide/svelte/icons/info";
    import { Button, buttonVariants } from "@milo-platform/ui/button";
    import * as Popover from "@milo-platform/ui/popover";
    import { resourceIcon } from "./icons";
    import type { PreviewField, PreviewLoader } from "./preview-types";
    import ResourceRelations from "./resource-relations.svelte";
    import type { RelationOptions } from "./relation-types";

    let { address, title, typeTitle, icon, status, revision, locale = "en", load, open, relations }: {
        address: string; title: string; typeTitle?: string; icon?: string;
        status?: "available" | "missing" | "unavailable"; revision?: string;
        locale?: "en" | "ru"; load?: PreviewLoader; open?: () => void; relations?: RelationOptions;
    } = $props();
    let shown = $state(false);
    let section = $state<"properties" | "relations">("properties");
    $effect(() => { void address; if (!shown || !relations || status !== "available") section = "properties"; });
    let fields = $state.raw<PreviewField[]>([]);
    let loading = $state(false), failed = $state(false), copied = $state(false);
    let retry = $state(0);
    const Icon = $derived(resourceIcon(icon));
    const text = $derived(locale === "ru" ? {
        preview: "Предпросмотр ресурса", open: "Открыть", copy: "Копировать ссылку",
        copied: "Скопировано", copyFailed: "Не удалось скопировать", loading: "Загрузка…",
        failed: "Не удалось загрузить свойства", retry: "Повторить", missing: "Ресурс отсутствует",
        unavailable: "Ресурс недоступен", revision: "Ревизия", address: "Адрес ресурса"
    } : {
        preview: "Resource preview", open: "Open", copy: "Copy reference",
        copied: "Copied", copyFailed: "Copy failed", loading: "Loading…",
        failed: "Could not load properties", retry: "Retry", missing: "Resource missing",
        unavailable: "Resource unavailable", revision: "Revision", address: "Resource address"
    });
    let copyFailed = $state(false);
    $effect(() => {
        const uri = address, loader = load;
        void revision; void retry;
        fields = []; failed = false; loading = false;
        if (!shown || section !== "properties" || status !== "available" || !loader) return;
        const request = new AbortController();
        loading = true;
        void untrack(() => loader(uri, request.signal)).then(value => {
            if (!request.signal.aborted) fields = value;
        }).catch(() => { if (!request.signal.aborted) failed = true; })
            .finally(() => { if (!request.signal.aborted) loading = false; });
        return () => request.abort();
    });
    $effect(() => { void address; void shown; copied = false; copyFailed = false; });
    async function copy() {
        const uri = address;
        try {
            await navigator.clipboard.writeText(uri);
            if (shown && address === uri) { copied = true; copyFailed = false; }
        } catch { if (shown && address === uri) copyFailed = true; }
    }
</script>

<Popover.Root bind:open={shown}>
    <Popover.Trigger class={buttonVariants({ variant: "ghost", size: "xs" })} aria-label={text.preview + " · " + title} title={text.preview}
        data-resource-preview-trigger>
        <Info aria-hidden="true" />
    </Popover.Trigger>
    <Popover.Content align="start" aria-label={text.preview} class="resource-preview-card">
        <Popover.Title>{text.preview}</Popover.Title>
        <div class="heading"><Icon aria-hidden="true" /><strong>{title}</strong></div>
        {#if typeTitle}<small>{typeTitle}</small>{/if}
        {#if revision}<small>{text.revision}: {revision}</small>{/if}
        {#if relations && status === "available"}
            <div class="actions" role="group" aria-label={locale === "ru" ? "Раздел предпросмотра" : "Preview section"}>
                <Button size="xs" variant={section === "properties" ? "default" : "outline"} aria-pressed={section === "properties"} onclick={() => section = "properties"}>{locale === "ru" ? "Свойства" : "Properties"}</Button>
                <Button size="xs" variant={section === "relations" ? "default" : "outline"} aria-pressed={section === "relations"} onclick={() => section = "relations"}>{locale === "ru" ? "Связи" : "Relations"}</Button>
            </div>
        {/if}
        {#if shown && section === "relations" && relations && status === "available"}
            <ResourceRelations {address} {revision} options={relations} {locale} />
        {:else}
        {#if status === "missing" || status === "unavailable"}
            <p role="status">{status === "missing" ? text.missing : text.unavailable}</p>
        {:else if !status || loading}<p role="status">{text.loading}</p>{/if}
        {#if status === "available" && fields.length}
            <dl>{#each fields as field}<dt>{field.label[locale]}</dt><dd>{field.value}</dd>{/each}</dl>
        {/if}
        {#if failed}<p role="alert">{text.failed}</p><Button size="xs" variant="outline" onclick={() => retry++}>{text.retry}</Button>{/if}
        {/if}
        <label>{text.address}<input value={address} readonly onfocus={(event) => event.currentTarget.select()} /></label>
        <div class="actions">
            {#if open}<Button size="sm" disabled={status !== "available"} onclick={() => { shown = false; open?.(); }}>{text.open}</Button>{/if}
            <Button size="sm" variant="outline" onclick={copy}>{copied ? text.copied : text.copy}</Button>
        </div>
        {#if copyFailed}<small role="alert">{text.copyFailed}</small>{/if}
    </Popover.Content>
</Popover.Root>

<style>
    .heading { display: flex; align-items: center; gap: .5rem; overflow-wrap: anywhere; }
    .heading :global(svg) { flex-shrink: 0; width: 1.25rem; height: 1.25rem; }
    dl { display: grid; grid-template-columns: minmax(0, 1fr) minmax(0, 1.5fr); gap: .25rem .5rem; overflow-wrap: anywhere; }
    dt, small, label { color: var(--muted-foreground); }
    dd { margin: 0; }
    label { display: grid; gap: .25rem; }
    input { min-width: 0; width: 100%; color: var(--foreground); }
    .actions { display: flex; flex-wrap: wrap; gap: .25rem; }
    :global(.resource-preview-card) { max-width: calc(100vw - 1rem); max-height: 70vh; overflow: auto; overflow-wrap: anywhere; }
</style>

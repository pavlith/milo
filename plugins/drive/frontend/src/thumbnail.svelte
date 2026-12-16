<script lang="ts">
    import type { Entry } from "../../shared/client";
    import { isCloud, type DesktopClient } from "../../shared/desktop-client";
    import { fileIcon } from "../../shared/file-icon";
    import { isPreviewImage, readThumbnail } from "./preview";

    let { client, entry, enabled }: { client: DesktopClient; entry: Entry; enabled: boolean } = $props();
    let tile = $state<HTMLDivElement>();
    let visible = $state(false);
    let image = $state("");
    const Icon = $derived(fileIcon(entry));
    const supported = $derived(enabled && !entry.trashed && entry.kind === "file" && isPreviewImage(entry.mime) &&
        (isCloud(entry.id) || entry.size <= 1024 * 1024));

    $effect(() => {
        const element = tile;
        if (!element || !supported) return;
        const observer = new IntersectionObserver(items => {
            visible = items.some(item => item.isIntersecting);
        }, { rootMargin: "96px" });
        observer.observe(element);
        return () => { observer.disconnect(); visible = false; };
    });

    $effect(() => {
        const id = entry.id;
        entry.updated; entry.version; entry.size;
        image = "";
        if (!supported || !visible) return;
        const scope = new AbortController();
        void readThumbnail(client, id, scope.signal).then(value => {
            if (!scope.signal.aborted) image = value;
        }).catch(() => {});
        return () => scope.abort();
    });
</script>

<div class="drive-thumbnail" bind:this={tile} aria-hidden="true">
    {#if image}
        <img src={image} alt="" onerror={() => { image = ""; }} />
    {:else}
        <Icon size={40} aria-hidden="true" />
    {/if}
</div>

<style>
    .drive-thumbnail { display: grid; place-items: center; aspect-ratio: 4 / 3; overflow: hidden; min-inline-size: 0;
        border-radius: 0.375rem; background: color-mix(in srgb, currentColor 5%, transparent); }
    .drive-thumbnail img { display: block; inline-size: 100%; block-size: 100%; object-fit: contain; }
</style>

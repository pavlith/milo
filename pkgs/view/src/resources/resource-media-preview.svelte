<script lang="ts">
    import { untrack } from "svelte";
    import { loadMediaPreview, type MediaLoader } from "./media-preview.ts";

    let { address, status, revision, label, load, locale = "en" }: {
        address: string; status?: "available" | "missing" | "unavailable";
        revision?: string; label: string; load: MediaLoader; locale?: "en" | "ru";
    } = $props();
    let host = $state<HTMLSpanElement>();
    let near = $state(false);
    let source = $state<string>();
    let loading = $state(false);

    $effect(() => {
        const element = host;
        if (!element) return;
        if (typeof IntersectionObserver === "undefined") { near = true; return; }
        const observer = new IntersectionObserver(entries => {
            if (entries.some(entry => entry.isIntersecting)) {
                near = true;
                observer.disconnect();
            }
        }, { rootMargin: "200px" });
        observer.observe(element);
        return () => observer.disconnect();
    });

    $effect(() => {
        const uri = address, version = revision, loader = load;
        source = undefined;
        loading = false;
        if (!near || status !== "available" || !version) return;
        const request = new AbortController();
        loading = true;
        void untrack(() => loadMediaPreview(loader, uri, version, request.signal))
            .then(value => { if (!request.signal.aborted) source = value; })
            .catch(() => { /* Non-image, unavailable or changed: keep the resource card. */ })
            .finally(() => { if (!request.signal.aborted) loading = false; });
        return () => request.abort();
    });
</script>

<span class="media-preview" bind:this={host} aria-busy={loading}>
    {#if source}
        <img src={source} alt={label} decoding="async" draggable="false" onerror={() => { source = undefined; }} />
    {:else if loading}
        <small role="status">{locale === "ru" ? "Загрузка изображения…" : "Loading image…"}</small>
    {/if}
</span>

<style>
    .media-preview { display: block; min-width: 0; min-height: 1px; }
    img { display: block; max-width: 100%; max-height: 32rem; object-fit: contain; border-radius: var(--radius); }
    small { color: var(--muted-foreground); }
</style>

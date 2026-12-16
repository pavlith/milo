<script lang="ts">
    import { untrack } from "svelte";
    import type { Locale, MailClient } from "../../shared/client";
    import type { connect } from "@milo-platform/plugin-ui";
    import { jobLabel, translator } from "../../shared/i18n";
    import { observeStatus } from "../../shared/status.svelte";

    let { client, locale, bridge }: { client: MailClient; locale: Locale; bridge: Awaited<ReturnType<typeof connect>> } = $props();
    const status = observeStatus(untrack(() => client));
    let t = $derived(translator(locale));
    let syncing = $derived(!status.unavailable && status.current?.kind === "sync" && status.current.state === "running");
    let content = $state<HTMLElement>();
    $effect(() => {
        const element = content;
        if (!element) return;
        const measure = () => bridge.setStatusWidth(element.getBoundingClientRect().width);
        const resize = new ResizeObserver(measure);
        resize.observe(element);
        measure();
        return () => resize.disconnect();
    });
</script>

<div bind:this={content} style="inline-size: max-content">
    {#if syncing}
        {@const label = t(jobLabel(status.current))}
        <p class="mail-ui milo-form mail-status-bar mail-inline-status mail-muted" role="status" title={label}>{label}</p>
    {/if}
</div>

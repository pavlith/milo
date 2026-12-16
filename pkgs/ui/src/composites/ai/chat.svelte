<!-- Local adaptation of the upstream Chat / Message Scroller pattern, without an extra dependency. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import { ArrowDown } from "@lucide/svelte";
    import Button from "../../components/button/button.svelte";

    let { children, label, latestLabel, viewport = $bindable<HTMLDivElement>(), following = $bindable(true) }: {
        children: Snippet; label: string; latestLabel: string; viewport?: HTMLDivElement; following?: boolean;
    } = $props();

    function follow() {
        following = true;
        if (viewport) viewport.scrollTop = viewport.scrollHeight;
    }
</script>

<div class="chat" data-slot="message-scroller">
    <!-- svelte-ignore a11y_no_noninteractive_tabindex (Scrollable transcript must be reachable by keyboard.) -->
    <div bind:this={viewport} class="viewport scrollbar-thin" data-slot="message-scroller-viewport"
        role="log" aria-label={label} tabindex="0"
        onscroll={(event) => {
            const node = event.currentTarget;
            following = node.scrollHeight - node.clientHeight - node.scrollTop <= 24;
        }}>
        <div class="content" data-slot="message-scroller-content">{@render children()}</div>
    </div>
    {#if !following}
        <div class="jump">
            <Button size="icon-sm" variant="outline" aria-label={latestLabel} title={latestLabel} onclick={follow}>
                <ArrowDown aria-hidden="true" />
            </Button>
        </div>
    {/if}
</div>

<style>
    .chat { position: relative; display: flex; flex: 1 1 0; min-height: 0; min-width: 0; flex-direction: column; overflow: hidden; }
    .viewport { flex: 1 1 0; min-height: 0; overflow: auto; overflow-anchor: none; }
    .viewport:focus-visible { outline: var(--milo-focus-width) solid var(--ring); outline-offset: var(--milo-focus-offset); }
    .content { display: flex; flex-direction: column; gap: var(--milo-space-6); padding: var(--milo-space-6); min-width: 0; overflow-wrap: anywhere; }
    .jump { position: absolute; inset-block-end: var(--milo-space-6); inset-inline-end: var(--milo-space-6); }
</style>

<script lang="ts">
    import type { Snippet } from "svelte";
    import NavigationItem from "./navigation-item.svelte";

    let { label, resizeLabel, expanded, toggle, height = $bindable(240), disabled = false, icon, children }: {
        label: string; resizeLabel: string; expanded: boolean; toggle: () => void;
        height?: number; disabled?: boolean; icon?: Snippet; children: Snippet;
    } = $props();
    const id = $props.id();
    let mounted = $state(false);
    let container: HTMLDivElement | null = $state(null);
    let drag: { y: number; height: number } | undefined;
    $effect(() => { if (expanded) mounted = true; else drag = undefined; });
    const clamp = (value: number) => Math.min(480, Math.max(96, value));
</script>

<svelte:window onkeydown={(event) => {
    if(event.key === "Escape" && expanded && !event.defaultPrevented && container?.contains(document.activeElement)) {
        event.preventDefault();drag=undefined;toggle();container.querySelector<HTMLButtonElement>(".sidebar-tray-toggle")?.focus();
    }
}}/>
<div class="sidebar-tray" bind:this={container} role="group" aria-label={label}>
    <div class="reveal" data-open={expanded || undefined} inert={!expanded} aria-hidden={!expanded}>
        <div class="reveal-inner">
            {#if mounted}
                <button type="button" role="slider" aria-label={resizeLabel} aria-orientation="vertical"
                    aria-valuemin={96} aria-valuemax={480} aria-valuenow={height} class="resize ui-focus"
                    onpointerdown={(event) => { if(event.button!==0)return;drag={y:event.clientY,height};event.currentTarget.setPointerCapture(event.pointerId);event.preventDefault(); }}
                    onpointermove={(event) => { if(drag)height=clamp(drag.height+drag.y-event.clientY); }}
                    onpointerup={() => { drag=undefined; }} onpointercancel={() => { drag=undefined; }}
                    onkeydown={(event) => {
                        if(event.key==="ArrowUp"||event.key==="ArrowDown"){event.preventDefault();height=clamp(height+(event.key==="ArrowUp"?24:-24));}
                        if(event.key==="Home"||event.key==="End"){event.preventDefault();height=event.key==="Home"?96:480;}
                    }}></button>
                <div {id} class="tray-content" style:--tray-height={`${height}px`}>{@render children()}</div>
            {/if}
        </div>
    </div>
    <NavigationItem {label} {expanded} {disabled} controls={id} {icon} onclick={toggle} class="sidebar-tray-toggle" />
</div>

<style>
    .sidebar-tray { min-inline-size: 0; }
    .reveal { display: grid; grid-template-rows: 0fr; transition: grid-template-rows var(--milo-motion-normal) ease-out; }
    .reveal[data-open] { grid-template-rows: 1fr; }
    .reveal-inner { min-block-size: 0; overflow: hidden; }
    .tray-content { block-size: min(55dvh, var(--tray-height)); min-inline-size: 0; overflow: hidden auto; overscroll-behavior: contain; scrollbar-width: var(--milo-scrollbar-width); }
    .resize { display:block;inline-size:100%;padding:0;background:transparent;border:0;block-size: var(--milo-space-2); cursor: row-resize; touch-action: none; border-block-start: 1px solid var(--border); }
    .resize:hover, .resize:focus-visible { border-color: var(--ring); }
    :global(.sidebar-tray-toggle[aria-expanded="false"] > .disclosure) { transform: rotate(-90deg); }
    @media (prefers-reduced-motion: reduce) { .reveal { transition: none; } }
</style>

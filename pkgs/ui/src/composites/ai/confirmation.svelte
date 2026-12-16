<!-- Adapted from the shadcn-svelte AI Elements Confirmation (Item + Button) pattern. -->
<script lang="ts">
    import type { Snippet } from "svelte";
    import { ShieldCheck } from "@lucide/svelte";
    import Button from "../../components/button/button.svelte";

    let { label, title, detail, description, permissions, approveLabel, rejectLabel, busy = false, approve, reject }: {
        label: string; title: string; detail: string; description?: string; permissions?: Snippet;
        approveLabel: string; rejectLabel: string; busy?: boolean; approve: () => void; reject: () => void;
    } = $props();
</script>

<section class="confirmation" data-slot="confirmation" aria-label={label}>
    <div class="heading"><ShieldCheck aria-hidden="true" /><h3>{label}</h3></div>
    <p>{title}</p>
    <pre>{detail}</pre>
    {#if description}<p class="description">{description}</p>{/if}
    {@render permissions?.()}
    <div class="actions">
        <Button size="xs" variant="outline" disabled={busy} onclick={reject}>{rejectLabel}</Button>
        <Button size="xs" disabled={busy} onclick={approve}>{approveLabel}</Button>
    </div>
</section>

<style>
    .confirmation { display: grid; gap: var(--milo-space-4); min-width: 0; padding: var(--milo-space-4); border: var(--milo-border-width) solid var(--border); border-radius: var(--milo-radius-surface); background: var(--background); }
    .heading { display: flex; align-items: center; gap: var(--milo-space-3); font-weight: 600; }
    .heading :global(svg) { flex: none; width: var(--milo-icon-size); height: var(--milo-icon-size); }
    pre { white-space: pre-wrap; overflow-wrap: anywhere; font-size: var(--milo-text-caption); }
    .description { color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: var(--milo-space-2); }
</style>

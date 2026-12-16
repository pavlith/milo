<script lang="ts">
    import { Ban, CircleAlert, CircleCheck, Clock, Hourglass } from "@lucide/svelte";

    let { state, label }: {
        state: "" | "queued" | "running" | "succeeded" | "completed" | "failed" | "cancelled";
        label: string;
    } = $props();

    let Icon = $derived(state === "failed" ? CircleAlert
        : state === "succeeded" || state === "completed" ? CircleCheck
        : state === "cancelled" ? Ban
        : state === "queued" ? Clock : Hourglass);
</script>

<span class="status" data-state={state}>
    <Icon aria-hidden="true" />
    <span>{label}</span>
</span>

<style>
    .status { display: inline-flex; align-items: center; gap: var(--milo-space-2); min-inline-size: 0; color: var(--muted-foreground); }
    .status :global(svg) { flex: none; inline-size: var(--milo-icon-size); block-size: var(--milo-icon-size); }
    .status[data-state="failed"] { color: var(--status-error); }
    .status[data-state="running"] { color: var(--status-info); }
    .status[data-state="succeeded"], .status[data-state="completed"] { color: var(--status-success); }
</style>

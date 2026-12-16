<script lang="ts">
    import type { Snippet } from "svelte";
    import { SectionHeader } from "@milo-platform/ui/section";
    let { title, children, actions }: { title: string; children: Snippet; actions?: Snippet } = $props();
    const id = $props.id();
</script>

<section aria-labelledby={id}>
    <SectionHeader {title} titleId={id} {actions} />
    {@render children()}
</section>

<style>
    section { display: grid; gap: var(--milo-space-2); min-inline-size: 0; }
</style>

<script lang="ts">
    import { EntityLabel } from "@milo-platform/view/presentation";
    import type { Entry } from "./client";
    import { fileIcon } from "./file-icon";

    let { entry, secondary }: { entry: Pick<Entry, "kind" | "name" | "mime">; secondary?: string } = $props();
    const Icon = $derived(fileIcon(entry));
</script>

<EntityLabel name={entry.name} {secondary}>
    {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
</EntityLabel>

<script lang="ts">
    import type { EditorRendererProps } from "$lib/editors/registry";
    let { tab }: EditorRendererProps = $props();
</script>

<section class="space-y-3 rounded-lg border bg-muted p-4 text-base">
    <h2 class="text-xl font-semibold">{tab.title}</h2>
    <p>This resource is rendered by the shared editor registry and opened by the shared navigation action.</p>
    <dl class="space-y-2 text-sm">
        <dt class="text-muted-foreground">Editor type</dt>
        <dd class="break-all">{tab.editorTypeId}</dd>
        <dt class="text-muted-foreground">Owner</dt>
        <dd class="break-all">{tab.ownerId}</dd>
        <dt class="text-muted-foreground">Session</dt>
        <dd class="break-all">{tab.id}</dd>
    </dl>
</section>

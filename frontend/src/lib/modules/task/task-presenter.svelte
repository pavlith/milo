<script lang="ts">
    import type { TaskPresentation } from "./presenter.ts";
    let { value }: { value: TaskPresentation } = $props();
</script>

<p class={value.mobile ? "font-semibold" : "text-sm font-medium wrap-anywhere"}>{value.title}</p>
{#if value.description}
    <p class={value.mobile ? "text-muted-foreground whitespace-pre-wrap" : "text-muted-foreground wrap-anywhere"}>{value.description}</p>
{/if}

<script lang="ts" generics="T extends string">
    let { options, value, label, change }: {
        options: readonly { value: T; label: string }[]; value: T; label: string; change: (value: T) => void;
    } = $props();
</script>
<div class="milo-ui-segmented" role="group" aria-label={label}>
    {#each options as option (option.value)}
        <button type="button" aria-pressed={option.value === value} onclick={() => change(option.value)}>{option.label}</button>
    {/each}
</div>

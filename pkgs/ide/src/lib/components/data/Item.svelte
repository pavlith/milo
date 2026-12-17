<script lang="ts">
    import type { HTMLButtonAttributes } from 'svelte/elements';
    import { cn } from '../../utils';
    let {
        active = false,
        class: classes,
        children,
        ...rest
    }: HTMLButtonAttributes & { active?: boolean } = $props();
</script>

<button
    type="button"
    class={cn(
        'flex w-full items-center justify-between truncate rounded px-2 py-1.5 text-left text-sm hover:bg-muted',
        active && 'bg-accent',
        classes
    )}
    {...rest}
>
    {@render children?.()}
</button>

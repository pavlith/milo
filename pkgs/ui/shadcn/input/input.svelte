<script lang="ts">
    import { cn, type WithElementRef } from "../../utils.js";
    import type { HTMLInputAttributes, HTMLInputTypeAttribute } from "svelte/elements";

    type InputType = Exclude<HTMLInputTypeAttribute, "file">;

    type Props = WithElementRef<
        Omit<HTMLInputAttributes, "type"> &
            ({ type: "file"; files?: FileList | null } | { type?: InputType; files?: undefined })
    >;

    let {
        ref = $bindable(null),
        value = $bindable(),
        type,
        files = $bindable(),
        class: className,
        "data-slot": dataSlot = "input",
        ...restProps
    }: Props = $props();

    const fieldClass = $derived(
        cn(
            "ui-focus border-input bg-background text-foreground placeholder:text-muted-foreground h-[max(2rem,var(--milo-control))] w-full min-w-0 rounded-md border px-2.5 text-(length:--milo-font-size) focus-visible:border-ring aria-invalid:border-destructive disabled:pointer-events-none disabled:opacity-(--milo-disabled-opacity) file:text-foreground file:me-2 file:h-6 file:border-0 file:bg-transparent file:text-sm file:font-medium",
            className
        )
    );
</script>

{#if type === "file"}
    <input bind:this={ref} data-slot={dataSlot} class={fieldClass} type="file" bind:files bind:value {...restProps} />
{:else}
    <input bind:this={ref} data-slot={dataSlot} class={fieldClass} {type} bind:value {...restProps} />
{/if}

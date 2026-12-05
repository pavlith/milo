<script lang="ts">
    import SearchIcon from "@lucide/svelte/icons/search";
    import XIcon from "@lucide/svelte/icons/x";
    import type { HTMLInputAttributes } from "svelte/elements";
    import { Button } from "../button/index.js";
    import { Input } from "../input/index.js";

    type Props = Omit<HTMLInputAttributes, "children" | "type" | "value" | "files"> & {
        value: string;
        label: string;
        clearLabel: string;
        change: (value: string) => void;
    };

    let {
        value, label, clearLabel, maxlength = 64, change, disabled, readonly, oninput,
        placeholder = label, "aria-label": ariaLabel = label, ...attributes
    }: Props = $props();

    let input = $state<HTMLInputElement | null>(null);

    function clear() {
        change("");
        input?.focus();
    }
</script>

<div class="milo-ui-search">
    <SearchIcon aria-hidden="true" />
    <Input
        {...attributes}
        bind:ref={input}
        type="search"
        {value}
        {maxlength}
        {disabled}
        {readonly}
        {placeholder}
        aria-label={ariaLabel}
        oninput={(event) => {
            change(event.currentTarget.value);
            oninput?.(event);
        }}
    />
    {#if value && !disabled && !readonly}
        <Button variant="ghost" size="icon" aria-label={clearLabel} title={clearLabel} onclick={clear}>
            <XIcon aria-hidden="true" />
        </Button>
    {/if}
</div>

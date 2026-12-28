<script lang="ts" generics="T">
    import type { Snippet, ComponentProps } from "svelte";
    import * as Dialog from "../components/dialog/index.js";
    import Command from "../components/command/command.svelte";
    import CommandInput from "../components/command/command-input.svelte";
    import CommandList from "../components/command/command-list.svelte";
    import CommandItem from "../components/command/command-item.svelte";
    import ModalDialog from "./modal-dialog.svelte";

    let {
        open = $bindable(false),
        query = $bindable(""),
        title,
        closeLabel,
        inputLabel = title,
        listLabel = title,
        items,
        keyOf,
        select,
        row,
        empty,
        resetOnOpen = true,
        onclose,
        selected = $bindable(''),
        input = $bindable(null),
        beforeList, results, footer,
        onOpenAutoFocus, onCloseAutoFocus, onInputKeydown,
        class: classes, placeholder, maxlength,

    }: {
        open?: boolean;
        query?: string;
        title: string;
        closeLabel: string;
        inputLabel?: string;
        listLabel?: string;
        items: readonly T[];
        keyOf: (item: T) => string;
        select: (item: T) => unknown;
        row: Snippet<[T]>;
        empty?: string;
        resetOnOpen?: boolean;
        onclose?: () => void;
        selected?: string;
        input?: HTMLInputElement | null;
        beforeList?: Snippet;
        results?: Snippet;
        footer?: Snippet;
        onOpenAutoFocus?: ComponentProps<typeof ModalDialog>['onOpenAutoFocus'];
        onCloseAutoFocus?: ComponentProps<typeof ModalDialog>['onCloseAutoFocus'];
        onInputKeydown?: (event: KeyboardEvent) => void;
        class?: string;
        placeholder?: string;
        maxlength?: number;
    } = $props();

</script>

<Dialog.Root
    {open}
    onOpenChange={(value) => {
        open = value;
        if (!value) onclose?.();
    }}
>
    <ModalDialog
        {title}
        {closeLabel}
        class={classes}
        {onCloseAutoFocus}
        onOpenAutoFocus={(event) => {
            if (onOpenAutoFocus) { onOpenAutoFocus(event); return; }
            event.preventDefault();
            if (resetOnOpen) query = "";
            input?.focus();
        }}
    >
        <Command shouldFilter={false} loop bind:value={selected}>
            <CommandInput bind:ref={input} bind:value={query} aria-label={inputLabel} {placeholder} {maxlength} onkeydown={onInputKeydown} />
            {@render beforeList?.()}
            {#if results}{@render results()}{:else}
            <CommandList aria-label={listLabel}>
                {#each items as item (keyOf(item))}
                    <CommandItem
                        value={keyOf(item)}
                        onSelect={() => {
                            void select(item);
                        }}
                    >
                        {@render row(item)}
                    </CommandItem>
                {:else}
                    {#if empty}<p role="status" class="p-2 text-sm">{empty}</p>{/if}
                {/each}
            </CommandList>
            {/if}
            {@render footer?.()}
        </Command>
    </ModalDialog>
</Dialog.Root>

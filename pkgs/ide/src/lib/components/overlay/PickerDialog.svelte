<script lang="ts" generics="T">
    import type { Snippet } from 'svelte';
    import { Input } from '@milo-platform/ui/input';
    import Modal from './Modal.svelte';
    import List from '../data/List.svelte';

    let {
        open = $bindable(false),
        query = $bindable(''),
        title,
        inputLabel = title,
        listLabel = title,
        items,
        select,
        row,
        empty,
        resetOnOpen = true,
        onclose,
    }: {
        open?: boolean;
        query?: string;
        title: string;
        inputLabel?: string;
        listLabel?: string;
        items: T[];
        select: (item: T) => unknown;
        row: Snippet<[T]>;
        empty?: string;
        resetOnOpen?: boolean;
        onclose?: () => void;
    } = $props();

    let input = $state<HTMLInputElement | null>(null);
    let list: { reset(): void; navigate(event: KeyboardEvent): void };

    function focusInput(event: Event) {
        event.preventDefault();
        if (resetOnOpen) query = '';
        list?.reset();
        input?.focus();
    }
</script>

<Modal bind:open {title} onfocusopen={focusInput} {onclose}>
    <Input
        bind:ref={input}
        bind:value={query}
        aria-label={inputLabel}
        oninput={() => list?.reset()}
        onkeydown={(event) => list?.navigate(event)}
    />
    <List bind:this={list} {items} label={listLabel} {select} {row} {empty} />
</Modal>

<script lang="ts">
    import { Toolbar } from '@milo-platform/ui/toolbar';
    import { Button } from '@milo-platform/ui/button';
    import { Input } from '@milo-platform/ui/input';
    import { CommandPicker } from '@milo-platform/ui/command';
    let open = $state(false);
    let query = $state('');
    let result = $state('');
    const items = $derived(
        ['Alpha', 'Beta'].filter((item) => item.toLowerCase().includes(query.toLowerCase()))
    );
</script>

<div class="ide">
    <Toolbar keyboard aria-label="Actions">
        <Button>Start</Button>
        <Button disabled>Unavailable</Button>
        <Button hidden>Hidden action</Button>
        <Input aria-label="Editable query" />
        <Button>End</Button>
    </Toolbar>
    <Button onclick={() => (open = true)}>Open picker</Button>
    <CommandPicker
        bind:open
        bind:query
        title="Choose item"
        closeLabel="Close"
        {items}
        keyOf={(item) => item}
        empty="No results"
        select={(item) => {
            result = item;
            open = false;
        }}
    >
        {#snippet row(item)}{item}{/snippet}
    </CommandPicker>
    <output aria-label="Chosen item">{result}</output>
</div>

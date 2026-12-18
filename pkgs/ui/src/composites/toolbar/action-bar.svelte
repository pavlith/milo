<script module lang="ts">
    export interface ActionBarItem {
        id: string;
        title: string;
        disabled?: boolean;
    }
</script>

<script lang="ts" generics="T extends ActionBarItem">
    import { Button } from "../../components/button/index.js";
    import Toolbar from "./toolbar.svelte";
    let {
        items,
        label,
        execute,
        shortcut,
        vertical = false,
    }: {
        items: readonly T[];
        label: string;
        execute: (item: T) => unknown;
        shortcut?: (item: T) => string | undefined;
        vertical?: boolean;
    } = $props();
</script>

<Toolbar variant="chrome" keyboard orientation={vertical ? "vertical" : "horizontal"} aria-label={label}>
    {#each items as item (item.id)}
        <Button
            size="sm"
            variant="ghost"
            disabled={item.disabled}
            title={shortcut?.(item)}
            onclick={() => {
                void execute(item);
            }}
        >
            {item.title}
        </Button>
    {/each}
</Toolbar>

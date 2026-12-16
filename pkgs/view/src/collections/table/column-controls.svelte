<script lang="ts">
    import { tick } from "svelte";
    import GripIcon from "@lucide/svelte/icons/grip-vertical";
    import { Button } from "@milo-platform/ui/button";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import type { ColumnEntry } from "./column-state.ts";
    type Columns = {
        entries: readonly ColumnEntry[];
        canToggle: (entry: ColumnEntry) => boolean;
        toggle: (id: string) => void;
        move: (id: string, target: string) => void | Promise<void>;
        reset: () => void;
    };

    let { columns, resetLabel, moveLabel, hint, disabled }: {
        columns: Columns;
        disabled?: boolean;
        resetLabel: string;
        moveLabel: (title: string) => string;
        hint: string;
    } = $props();

    const hintId = $props.id();
    let dragging = $state<string>();
    let target = $state<string>();
    let announcement = $state("");
    const movable = $derived(columns.entries.filter(entry => entry.column.reorderable !== false).map(entry => entry.column.id));

    function start(event: DragEvent, id: string) {
        if (disabled || !event.dataTransfer) return;
        event.dataTransfer.effectAllowed = "move";
        event.dataTransfer.setData("application/x-milo-column", id);
        dragging = id;
    }

    export function end() {
        dragging = target = undefined;
    }

    function over(event: DragEvent, id: string) {
        if (disabled || !dragging || dragging === id || !movable.includes(id)) {
            target = undefined;
            return;
        }
        event.preventDefault();
        target = id;
    }

    function drop(event: DragEvent, id: string) {
        if (!disabled && dragging && target === id) {
            event.preventDefault();
            columns.move(dragging, id);
        }
        end();
    }

    async function keydown(event: KeyboardEvent, id: string) {
        if (disabled || (event.key !== "ArrowUp" && event.key !== "ArrowDown")) return;
        event.preventDefault();
        const to = movable[movable.indexOf(id) + (event.key === "ArrowUp" ? -1 : 1)];
        if (!to) return;
        const handle = event.currentTarget as HTMLElement;
        await columns.move(id, to);
        const index = columns.entries.findIndex(entry => entry.column.id === id);
        if (index >= 0) announcement = columns.entries[index].column.title + " · " + (index + 1) + " / " + columns.entries.length;
        await tick();
        if (document.activeElement === document.body || document.activeElement === handle) handle.focus();
    }
</script>

<ul>
    {#each columns.entries as entry (entry.column.id)}
        {@const { id, title: label, reorderable } = entry.column}
        <li class:dragging={dragging === id} class:target={target === id}
            class:after={target === id && dragging && movable.indexOf(dragging) < movable.indexOf(id)}
            ondragover={(event) => over(event, id)} ondrop={(event) => drop(event, id)}>
            <Button size="icon" variant="ghost" class="handle" disabled={disabled || reorderable === false || movable.length < 2}
                draggable={!disabled && reorderable !== false && movable.length > 1}
                aria-label={moveLabel(label)} aria-describedby={hintId} aria-keyshortcuts="ArrowUp ArrowDown"
                ondragstart={(event: DragEvent) => start(event, id)} ondragend={end}
                onkeydown={(event: KeyboardEvent) => keydown(event, id)}>
                <GripIcon aria-hidden="true" />
            </Button>
            <label>
                <Checkbox checked={entry.visible} disabled={disabled || !columns.canToggle(entry)} onchange={() => columns.toggle(id)} />
                <span title={label}>{label}</span>
            </label>
        </li>
    {/each}
</ul>
<p id={hintId}>{hint}</p>
<span class="announcement" role="status">{announcement}</span>
<Button size="sm" variant="outline" {disabled} onclick={columns.reset}>{resetLabel}</Button>

<style>
    ul { list-style: none; padding: 0; margin: 0; }
    li, label { display: flex; align-items: center; gap: var(--milo-space-3); }
    li { block-size: var(--milo-row); border-radius: var(--milo-radius-control); }
    li:is(:hover, :focus-within, .dragging) { background: var(--accent); color: var(--accent-foreground); }
    li.dragging { opacity: var(--milo-disabled-opacity); }
    li.target { box-shadow: inset 0 var(--milo-focus-width) var(--ring); }
    li.target.after { box-shadow: inset 0 calc(-1 * var(--milo-focus-width)) var(--ring); }
    li :global(.handle:enabled) { cursor: grab; }
    li :global(.handle:active) { cursor: grabbing; }
    label { flex: 1; min-inline-size: 0; block-size: 100%; }
    label:has(:global(input:enabled)) { cursor: pointer; }
    label span { overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    p { margin: 0; color: var(--muted-foreground); font-size: var(--milo-text-caption); }
    .announcement { position: absolute; width: 1px; height: 1px; clip-path: inset(50%); overflow: hidden; }
</style>

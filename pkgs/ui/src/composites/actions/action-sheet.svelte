<script lang="ts">
    import type { ComponentProps } from "svelte";
    import ActionMenu from "./action-menu.svelte";

    let props: Omit<ComponentProps<typeof ActionMenu>, "sheet"> = $props();
    let menu: ActionMenu;
    export function show(origin?: HTMLElement) {
        menu.show(origin);
    }
</script>

<ActionMenu bind:this={menu} {...props} sheet />

<script lang="ts">
    import Plus from "@lucide/svelte/icons/plus";
    import Ellipsis from "@lucide/svelte/icons/ellipsis";
    import { SidebarActionMenu, SidebarIconAction } from "@milo-platform/ui/sidebar";
    import { useActions } from "../../runtime/actions/context.ts";
    import type { SidebarAction } from "../../runtime/contributions.ts";
    import { useWorkbenchPresentation } from "../../shared/components/context.ts";
    import { sidebarControls } from "./sidebar-actions.ts";

    let { items, title }: {
        items: readonly { owner: string; actions?: readonly SidebarAction[] }[];
        title: string;
    } = $props();
    const registry = useActions();
    const { translate: t } = useWorkbenchPresentation();
    const controls = $derived.by(() => {
        $registry;
        return sidebarControls(items, registry, $t);
    });
    let primary = $derived(controls.filter(({ placement }) => placement === "header"));
    let create = $derived(controls.filter(({ placement }) => placement === "create"));
    let overflow = $derived(controls.filter(({ placement }) => placement === "overflow"));
</script>

{#each primary as action (action.id)}
    <SidebarIconAction {action} />
{/each}
{#if create.length === 1 && create[0]}
    <SidebarIconAction action={{ ...create[0], icon: Plus }} />
{:else if create.length}
    <SidebarActionMenu label={$t("workbench.view.create", title)} icon={Plus} actions={create} />
{/if}
{#if overflow.length}
    <SidebarActionMenu label={$t("workbench.view.actions", title)} icon={Ellipsis} actions={overflow} />
{/if}

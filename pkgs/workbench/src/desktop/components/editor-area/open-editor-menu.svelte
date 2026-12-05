<script lang="ts">
    import { buttonVariants } from "@milo-platform/ui/button";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import ShellAction from "../../../shared/components/shell-action.svelte";
    import {
        DropdownMenu,
        DropdownMenuContent,
        DropdownMenuItem,
        DropdownMenuSeparator,
        DropdownMenuTrigger,
    } from "@milo-platform/ui/dropdown-menu";
    import * as Tooltip from "@milo-platform/ui/tooltip";
    import { mergeProps } from "bits-ui";
    import type { EditorChoice, EditorTab } from "@milo-platform/workbench/editors/model";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import { Check, Columns2, Ellipsis, Maximize2, Merge, Minimize2, MoveHorizontal, Plus, X } from "@lucide/svelte";

    interface Props {
        choices: readonly EditorChoice[];
        tabs: readonly EditorTab[];
        activeId: string | null;
        onopen: (choice: EditorChoice) => void;
        onselecttab: (id: string) => void;
        onsplit?: () => void;
        onfocusother?: () => void;
        onmerge?: () => void;
        onmaximize?: () => void;
        maximized?: boolean;
        onclosegroup?: () => void;
    }

    let {
        choices,
        tabs,
        activeId,
        onopen,
        onselecttab,
        onsplit,
        onfocusother,
        onmerge,
        onmaximize,
        maximized = false,
        onclosegroup,
    }: Props = $props();
    let openTabMenu = $state(false);
    let moreActionsMenu = $state(false);
    const tooltip = Tooltip.createTether<string>();
    const triggerClass = buttonVariants({ variant: "ghost", size: "icon-xs", class: "mx-0.5" });
</script>

<Toolbar variant="chrome" class="shrink-0" style="--milo-toolbar-gap: 0px" aria-label={$t("workbench.editor.groupActions")}>
    <DropdownMenu bind:open={openTabMenu}>
        <Tooltip.Trigger tether={tooltip} payload={$t("workbench.tab.open")}>
            {#snippet child({ props: tooltipProps })}
                <DropdownMenuTrigger>
                    {#snippet child({ props })}
                        <button
                            {...mergeProps(tooltipProps, props)}
                            type="button"
                            class={triggerClass}
                            aria-label={$t("workbench.tab.open")}
                            data-open-tab
                        >
                            <Plus />
                        </button>
                    {/snippet}
                </DropdownMenuTrigger>
            {/snippet}
        </Tooltip.Trigger>
        <DropdownMenuContent align="end">
            {#each choices as choice (choice.id)}
                <DropdownMenuItem onSelect={() => onopen(choice)}>
                    {#if choice.icon}<choice.icon />{/if}
                    {$t(choice.title)}
                </DropdownMenuItem>
            {:else}
                <DropdownMenuItem disabled>{$t("pane.empty.title")}</DropdownMenuItem>
            {/each}
        </DropdownMenuContent>
    </DropdownMenu>
    {#if onsplit}
        <Tooltip.Trigger tether={tooltip} payload={$t("workbench.editor.split")}>
            {#snippet child({ props })}
                <ShellAction
                    {...props}
                    class="mx-0.5"
                    label={$t("workbench.editor.split")}
                    onclick={onsplit}
                >
                    <Columns2 />
                </ShellAction>
            {/snippet}
        </Tooltip.Trigger>
    {/if}
    {#if tabs.length || onfocusother || onmerge}
        <DropdownMenu bind:open={moreActionsMenu}>
            <Tooltip.Trigger tether={tooltip} payload={$t("workbench.editor.moreActions")}>
                {#snippet child({ props: tooltipProps })}
                    <DropdownMenuTrigger>
                        {#snippet child({ props })}
                            <button
                                {...mergeProps(tooltipProps, props)}
                                type="button"
                                class={triggerClass}
                                aria-label={$t("workbench.editor.moreActions")}
                            >
                                <Ellipsis />
                            </button>
                        {/snippet}
                    </DropdownMenuTrigger>
                {/snippet}
            </Tooltip.Trigger>
            <DropdownMenuContent align="end">
                {#each tabs as tab (tab.id)}
                    <DropdownMenuItem onSelect={() => onselecttab(tab.id)}>
                        {#if tab.id === activeId}<Check />{:else if tab.icon}<tab.icon />{/if}
                        {$t(tab.title)}
                    </DropdownMenuItem>
                {/each}
                {#if tabs.length && (onfocusother || onmerge)}
                    <DropdownMenuSeparator />
                {/if}
                {#if onfocusother}
                    <DropdownMenuItem onSelect={onfocusother}>
                        <MoveHorizontal />{$t("workbench.editor.focusOther")}
                    </DropdownMenuItem>
                {/if}
                {#if onmaximize}
                    <DropdownMenuItem onSelect={onmaximize}>
                        {#if maximized}<Minimize2 />{:else}<Maximize2 />{/if}
                        {$t(maximized ? "workbench.editor.restoreGroup" : "workbench.editor.maximizeGroup")}
                    </DropdownMenuItem>
                {/if}
                {#if onmerge}
                    <DropdownMenuItem onSelect={onmerge}>
                        <Merge />{$t("workbench.editor.mergeGroups")}
                    </DropdownMenuItem>
                {/if}
            </DropdownMenuContent>
        </DropdownMenu>
    {/if}
    {#if onclosegroup}
        <Tooltip.Trigger tether={tooltip} payload={$t("workbench.editor.closeGroup")}>
            {#snippet child({ props })}
                <ShellAction
                    {...props}
                    class="mx-0.5"
                    label={$t("workbench.editor.closeGroup")}
                    onclick={onclosegroup}
                >
                    <X />
                </ShellAction>
            {/snippet}
        </Tooltip.Trigger>
    {/if}
    <Tooltip.Root tether={tooltip}>
        {#snippet children({ payload })}
            {#if !openTabMenu && !moreActionsMenu}
                <Tooltip.Content side="bottom" sideOffset={4}>{payload}</Tooltip.Content>
            {/if}
        {/snippet}
    </Tooltip.Root>
</Toolbar>

<script lang="ts">
    import { Button, buttonVariants } from "$lib/components/ui/button";
    import {
        DropdownMenu,
        DropdownMenuContent,
        DropdownMenuItem,
        DropdownMenuSeparator,
        DropdownMenuTrigger,
    } from "$lib/components/ui/dropdown-menu";
    import type { EditorChoice, EditorTab } from "$lib/editors/model";
    import { t } from "$lib/i18n";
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

    let { choices, tabs, activeId, onopen, onselecttab, onsplit, onfocusother, onmerge, onmaximize, maximized = false, onclosegroup }: Props = $props();
    const triggerClass = buttonVariants({ variant: "ghost", size: "icon-sm", class: "m-0.5 shrink-0 transition-none" });
</script>

<div class="flex shrink-0 items-center" role="group" aria-label={$t("workbench.editor.groupActions")}>
    <DropdownMenu>
        <DropdownMenuTrigger
            class={triggerClass}
            aria-label={$t("workbench.tab.open")}
            title={$t("workbench.tab.open")}
            data-open-tab
        >
            <Plus />
        </DropdownMenuTrigger>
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
        <Button
            variant="ghost"
            size="icon-sm"
            class="m-0.5 shrink-0 transition-none"
            aria-label={$t("workbench.editor.split")}
            title={$t("workbench.editor.split")}
            onclick={onsplit}
        ><Columns2 /></Button>
    {/if}
    {#if tabs.length || onfocusother || onmerge}
        <DropdownMenu>
            <DropdownMenuTrigger
                class={triggerClass}
                aria-label={$t("workbench.editor.moreActions")}
                title={$t("workbench.editor.moreActions")}
            ><Ellipsis /></DropdownMenuTrigger>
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
        <Button
            variant="ghost"
            size="icon-sm"
            class="m-0.5 shrink-0 transition-none"
            aria-label={$t("workbench.editor.closeGroup")}
            title={$t("workbench.editor.closeGroup")}
            onclick={onclosegroup}
        ><X /></Button>
    {/if}
</div>

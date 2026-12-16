<script lang="ts">
    import { Button, buttonVariants } from "@milo-platform/ui/button";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem } from "@milo-platform/ui/dropdown-menu";
    import { ContextMenu, ContextMenuTrigger, ContextMenuContent, ContextMenuItem } from "@milo-platform/ui/context-menu";
    import { EntityLink } from "@milo-platform/view/presentation";
    import { SelectionCheckbox } from "@milo-platform/view/selection-toolbar";
    import { toggleSelection } from "@milo-platform/view/selection";
    import Circle from "@lucide/svelte/icons/circle";
    import CircleDot from "@lucide/svelte/icons/circle-dot";
    import CircleCheck from "@lucide/svelte/icons/circle-check";
    import CircleX from "@lucide/svelte/icons/circle-x";
    import Ellipsis from "@lucide/svelte/icons/ellipsis";
    import CornerDownRight from "@lucide/svelte/icons/corner-down-right";
    import LabelChips from "./label-chips.svelte";
    import PropertyMenu from "./task-property-menu.svelte";
    import { localDate, maxTaskSelection, statusLabel, priorities, type Label, type PatchField, type StatusDefinition, type Task } from "./client";
    import { translator, type Locale } from "./i18n";

    let { task, locale, definitions, labels, selected = $bindable<string[]>([]), disabled, board = false, selectable = true,
        canUp, canDown, open, openParent, patch, move, createChild }: {
        task: Task; locale: Locale; definitions: readonly StatusDefinition[]; labels: readonly Label[];
        selected?: string[]; disabled?: boolean; board?: boolean; selectable?: boolean; canUp?: boolean; canDown?: boolean;
        open: () => void; openParent: () => void; patch: (field: PatchField, value: string) => void;
        move: (direction: -1 | 1) => void; createChild: () => void;
    } = $props();
    const t = $derived(translator(locale));
    const category = $derived(definitions.find(item => item.id === task.status)?.category);
    const StatusIcon = $derived(category === "completed" ? CircleCheck : category === "started" ? CircleDot : category === "cancelled" ? CircleX : Circle);
    const statusOptions = $derived(definitions.map(({ id }) => ({ value: id, label: statusLabel(id, definitions, t) })));
    const priorityOptions = $derived(priorities.map(value => ({ value, label: t(value) })));
    const dueText = $derived(task.due ? new Intl.DateTimeFormat(locale, { timeZone: "UTC", month: "short", day: "numeric", year: "numeric" }).format(new Date(task.due)) : t("noDue"));
    const actions = $derived([
        { id: "open", label: t("open"), run: open },
        { id: "child", label: t("newChild"), run: createChild },
        ...(task.parent ? [{ id: "parent", label: t("parent"), run: openParent }] : []),
        ...(canUp || canDown ? [{ id: "up", label: t("moveUp"), run: () => move(-1), disabled: !canUp }, { id: "down", label: t("moveDown"), run: () => move(1), disabled: !canDown }] : []),
    ]);
    const overdue = $derived(!!task.due && task.due < localDate() && category !== "completed" && category !== "cancelled");
</script>

<div class="task-compact" class:board class:selected-row={selected.includes(task.id)}>
    <div class="task-main">
        {#if selectable}<SelectionCheckbox bind:value={selected} id={task.id} label={t("selectTask") + " · " + task.title} limit={maxTaskSelection} {disabled} />{/if}
        {#if task.parent}
            <Button size="icon-xs" variant="ghost" aria-label={t("parent")} title={t("parent")} onclick={openParent} {disabled}><CornerDownRight aria-hidden="true" /></Button>
        {/if}
        <PropertyMenu label={t("setStatus")} value={task.status} options={statusOptions} {disabled} change={value => patch("status", value)}>
            {#snippet trigger()}<StatusIcon aria-hidden="true" />{/snippet}
        </PropertyMenu>
        <div class="task-title">
            <ContextMenu>
                <ContextMenuTrigger {disabled}>
                    {#snippet child({ props })}
                        <EntityLink {...props} {disabled} aria-pressed={selectable ? selected.includes(task.id) : undefined}
                            onclick={() => {
                                if (selectable) selected = toggleSelection(selected, task.id, maxTaskSelection);
                                else open();
                            }}>{task.title}</EntityLink>
                    {/snippet}
                </ContextMenuTrigger>
                <ContextMenuContent>
                    {#each actions as action (action.id)}
                        <ContextMenuItem disabled={disabled || ("disabled" in action && action.disabled)} onSelect={action.run}>{action.label}</ContextMenuItem>
                    {/each}
                </ContextMenuContent>
            </ContextMenu>
        </div>
    </div>
    <div class="task-meta">
        {#if task.project}<span class="task-project" title={task.project}>{task.project}</span>{/if}
        <LabelChips labels={labels.filter(label => task.labelIds.includes(label.id))} />
        <PropertyMenu label={t("setPriority")} value={task.priority} options={priorityOptions} {disabled} change={value => patch("priority", value)} />
        <PropertyMenu label={t("setDue") + " · " + dueText} options={[{ value: localDate(), label: t("today") }, { value: "", label: t("clearDue") }]} {disabled} change={value => patch("due", value)}>
            {#snippet trigger()}<span class:overdue>{dueText}</span>{/snippet}
        </PropertyMenu>
        <DropdownMenu>
            <DropdownMenuTrigger type="button" class={buttonVariants({ variant: "ghost", size: "icon-xs" })}
                aria-label={t("taskMenu") + " · " + task.title} title={t("taskMenu")} {disabled}><Ellipsis aria-hidden="true" /></DropdownMenuTrigger>
            <DropdownMenuContent align="end">
                {#each actions as action (action.id)}
                    <DropdownMenuItem disabled={disabled || ("disabled" in action && action.disabled)} onSelect={action.run}>{action.label}</DropdownMenuItem>
                {/each}
            </DropdownMenuContent>
        </DropdownMenu>
    </div>
</div>

<style>
    .task-compact { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); min-inline-size: 0; inline-size: 100%; padding: var(--milo-space-1); border-radius: var(--milo-radius-control); }
    .task-main { display: flex; align-items: center; flex: 1 1 12rem; min-inline-size: 0; gap: var(--milo-space-1); }
    .task-title { min-inline-size: 0; overflow-wrap: anywhere; }
    .task-meta { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-1); min-inline-size: 0; }
    .task-project { font-size: var(--milo-text-caption); color: var(--muted-foreground); max-inline-size: 12rem; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
    .board { flex-direction: column; align-items: stretch; }
    .board .task-main { flex: 0 1 auto; }
    .board .task-meta { justify-content: flex-start; }
    .selected-row { background: var(--selection); color: var(--selection-foreground); }
    .overdue { color: var(--destructive); }
</style>

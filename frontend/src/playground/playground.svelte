<script lang="ts">
    import { TextEditor } from "@milo-platform/editor/rich-text";
    import { emptyDocument } from "@milo-platform/editor/document";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { Switch } from "@milo-platform/ui/switch";
    import { Select } from "@milo-platform/ui/select";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { Progress } from "@milo-platform/ui/progress";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { SectionHeader } from "@milo-platform/ui/section";
    import { SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { ActionMenu } from "@milo-platform/ui/action-menu";
    import { ListView, ListItem } from "@milo-platform/view/list";
    import { DataTable } from "@milo-platform/view/table";
    import { Board } from "@milo-platform/view/board";
    import { FilterBar, FilterButton } from "@milo-platform/view/filters";

    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { ObjectPresenter } from "@milo-platform/view/presentation";
    import SidebarPlayground from "./sidebar-playground.svelte";
    type Density = "compact" | "comfortable" | "touch";
    type Status = "todo" | "done";
    const columns = [{ value: "todo" as const, label: "To do" }, { value: "done" as const, label: "Done" }];
    const tableColumns = [{ id: "title", title: "Title" }, { id: "status", title: "Status" }];
    let richDocument = $state.raw(emptyDocument());
    const editorLabels = { editor: "Rich text", toolbar: "Text formatting", bold: "Bold", italic: "Italic", heading: "Heading", bullets: "Bullets", ordered: "Numbered list", quote: "Quote", callout: "Callout", divider: "Divider", columns: "Columns", toggle: "Toggle block", taskList: "Task list", taskItem: "Task", code: "Code", table: "Table", addRow: "Add row", deleteTable: "Delete table", undo: "Undo", redo: "Redo", invalid: "Unsupported or oversized document", reference: "Reference", referenceAddress: "Resource address", referenceLabel: "Display label", insertReference: "Insert reference", paragraph: "Text", heading1: "Heading 1", heading2: "Heading 2", heading3: "Heading 3", slashMenu: "Insert block", slashEmpty: "No matching commands", cancel: "Cancel" };
    let dark = $state(false);
    let density = $state<Density>("compact");
    let width = $state("auto");
    let query = $state("");
    let title = $state("");
    let notes = $state("");
    let enabled = $state(false);
    let checked = $state(false);
    let invalid = $state(false);
    let loading = $state(false);
    let fail = $state(false);
    let onlyDone = $state(false);
    let count = $state(20);
    let status = $state("Ready");
    let confirm: ConfirmDialog;
    let menu: ActionMenu;
    let surface: HTMLElement;
    const items = Array.from({ length: 1000 }, (_, index) => ({
        id: index + 1, title: "Sample " + (index + 1),
        status: (index % 2 ? "done" : "todo") as Status,
    }));
    const visible = $derived(items.slice(0, count).filter(item =>
        (!onlyDone || item.status === "done") && item.title.toLowerCase().includes(query.toLowerCase())));
    $effect(() => {
        document.documentElement.classList.toggle("dark", dark);
        document.documentElement.dataset.density = density;
    });
</script>

<main bind:this={surface} tabindex="-1" class="playground">
    <section><h2>Rich-text editor</h2><TextEditor bind:content={richDocument} labels={editorLabels} /></section>
    <header>
        <h1>Milo UI Playground</h1>
        <p>Development-only fixture. All data and actions are local.</p>
        <Toolbar aria-label="Preview controls">
            <label for="playground-theme">Theme <Select id="playground-theme" value={dark ? "dark" : "light"} onchange={(event) => dark = event.currentTarget.value === "dark"}>
                <option value="light">Light</option><option value="dark">Dark</option>
            </Select></label>
            <label for="playground-density">Density <Select id="playground-density" value={density} onchange={(event) => density = event.currentTarget.value as Density}>
                <option value="compact">Compact</option><option value="comfortable">Comfortable</option><option value="touch">Touch</option>
            </Select></label>
            <label for="playground-width">Width <Select id="playground-width" bind:value={width}>
                <option value="auto">Available</option><option value="320px">320 px</option><option value="360px">360 px</option><option value="412px">412 px</option><option value="768px">768 px</option>
            </Select></label>
        </Toolbar>
    </header>
    <div class="preview" style:inline-size={width === "auto" ? "100%" : width}>
        <section>
            <SectionHeader title="Primitives" />
            <Toolbar aria-label="Button states">
                <Button onclick={() => status = "Primary activated"}>Primary</Button>
                <Button variant="outline" onclick={() => status = "Outline activated"}>Outline</Button>
                <Button variant="ghost" onclick={() => status = "Ghost activated"}>Ghost</Button>
                <Button disabled>Disabled</Button><Button loading>Loading</Button>
            </Toolbar>
            <FormField label="Title" required error={invalid ? "Enter a title" : undefined}>
                {#snippet children(control)}<Input {...control} bind:value={title} />{/snippet}
            </FormField>
            <FormField label="Notes" description="Optional">
                {#snippet children(control)}<Textarea {...control} bind:value={notes} rows={3} />{/snippet}
            </FormField>
            <Toolbar aria-label="Form states">
                <label for="playground-invalid"><Checkbox id="playground-invalid" bind:checked={invalid} /> Invalid field</label>
                <label for="playground-checked"><Checkbox id="playground-checked" bind:checked /> Selected</label>
            </Toolbar>
            <Progress value={65} aria-label="Example progress" />
        </section>
        <section>
            <SectionHeader title="Compositions and feedback" />
            <SettingsGroup title="Example settings">
                <SettingsRow>
                    <label for="playground-switch">Enable sample</label>
                    {#snippet actions()}<Switch id="playground-switch" bind:checked={enabled} />{/snippet}
                </SettingsRow>
            </SettingsGroup>
            <Toolbar aria-label="Overlay examples">
                <Button onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirm.show(event.currentTarget)}>Confirm</Button>
                <Button onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => menu.show(event.currentTarget)}>Actions</Button>
                <label for="playground-fail"><Checkbox id="playground-fail" bind:checked={fail} /> Fail confirmation</label>
                <label for="playground-loading"><Checkbox id="playground-loading" bind:checked={loading} /> Show loading</label>
            </Toolbar>
            <InlineStatus message={status} />
            {#if loading}<LoadingState message="Loading example" />{/if}
            <EmptyState message="Nothing to display" />
            <ErrorState message="Example error">
                {#snippet retry()}<Button variant="outline" onclick={() => status = "Retried"}>Retry</Button>{/snippet}
            </ErrorState>
            <ConfirmDialog bind:this={confirm} title="Confirm sample" description="No data is changed."
                confirmLabel="Confirm" cancelLabel="Cancel" errorMessage="Example failure"
                sheet={density === "touch"} fallback={() => surface} confirm={() => {
                    if (fail) throw Error("Sample error");
                    status = "Confirmed";
                }} />
            <ActionMenu bind:this={menu} label="Sample actions" closeLabel="Close" sheet={density === "touch"}
                groups={[{ id: "sample", actions: [{ id: "run", label: "Run example", run: () => { status = "Action invoked"; } }, { id: "disabled", label: "Disabled", disabled: true, run: () => {} }] }]}
                fallback={() => surface} />
        </section>
        <section>
            <SectionHeader title="Sidebars" />
            <SidebarPlayground />
        </section>
        <section>
            <SectionHeader title="Collections" count={visible.length} />
            <CollectionView page={{ items: visible, loaded: !loading, loading, failed: fail }}
                loading="Loading samples" failed="Cannot load samples" empty="No samples" searching={!!query} noResults="No matching samples">
                {#snippet retry()}<Button variant="outline" onclick={() => fail = false}>Retry</Button>{/snippet}
                {#snippet toolbar()}
                    <FilterBar label="Filters">
                        {#snippet search()}<SearchInput value={query} label="Search samples" clearLabel="Clear search" change={(next) => query = next} />{/snippet}
                        <FilterButton label="Done only" active={onlyDone} onclick={() => onlyDone = !onlyDone} />
                        <Button variant="outline" onclick={() => count = count === 20 ? 1000 : 20}>{count === 20 ? "Load 1,000" : "Load 20"}</Button>
                    </FilterBar>
                {/snippet}
                <div class="collection">
                    <ListView items={visible} keyOf={(item) => item.id} aria-label="Sample list">
                        {#snippet row(item)}
                            <ListItem separator>
                                <ObjectPresenter value={item} kind={item.status} presenters={{}}>
                                    {#snippet fallback(sample)}{sample.title} · {sample.status}{/snippet}
                                </ObjectPresenter>
                            </ListItem>
                        {/snippet}
                    </ListView>
                </div>
                <DataTable items={visible.slice(0, 20)} columns={tableColumns} keyOf={(item) => item.id} aria-label="Sample table" minWidth="20rem">
                    {#snippet cell(item, column)}{column.id === "title" ? item.title : item.status}{/snippet}
                </DataTable>
                <Board {columns} items={visible.slice(0, 12)} columnOf={(item) => item.status} keyOf={(item) => item.id}
                    label="Sample board" showCounts empty="No items">
                    {#snippet card(item)}{item.title}{/snippet}
                </Board>
            </CollectionView>
        </section>
    </div>
</main>

<style>
    .playground { overflow: auto; padding: 1rem; height: 100%; color: var(--foreground); background: var(--background); }
    header, section, .preview { display: grid; gap: var(--milo-space-4); min-inline-size: 0; }
    header { margin-block-end: 1rem; }
    h1 { font-size: var(--milo-text-heading); font-weight: 600; }
    .preview { box-sizing: border-box; max-inline-size: 100%; }
    section { border: var(--milo-border-width) solid var(--border); border-radius: var(--milo-radius-surface); padding: var(--milo-space-4); }
    .collection { max-block-size: 18rem; overflow: auto; }
</style>

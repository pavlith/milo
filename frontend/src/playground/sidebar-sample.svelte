<script lang="ts">
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash-2";
    import { TreeView } from "@milo-platform/view/tree";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";

    let folders = $state([
        { id: "inbox", title: "Inbox" },
        { id: "archive", title: "An archive with a long title that truncates at the sidebar width" },
        { id: "shared", title: "Shared" },
    ]);
    let selected = $state("inbox");
    let expanded = $state(true);
</script>

<TreeView items={[{ id: "folders" }]} keyOf={(item) => item.id} isExpanded={() => expanded}>
    {#snippet header(_item, open, controls)}
        <NavigationItem label="Folders" variant="section" {controls} expanded={open} onclick={() => expanded = !open} />
    {/snippet}
    {#snippet branchChildren()}
        {#each folders as folder (folder.id)}
            <NavigationItem label={folder.title} selected={selected === folder.id} onclick={() => selected = folder.id}
                actionPolicy={folder.id === "shared" ? "overflow" : "hover-focus"} overflowLabel={"Actions for " + folder.title}
                actionItems={[
                    { id: "edit", label: "Rename " + folder.title, icon: Pencil, run: () => { folder.title += " (renamed)"; } },
                    { id: "remove", label: "Remove " + folder.title, icon: Trash, destructive: true,
                        run: () => { folders = folders.filter(({ id }) => id !== folder.id); } },
                ]} />
        {/each}
    {/snippet}
</TreeView>

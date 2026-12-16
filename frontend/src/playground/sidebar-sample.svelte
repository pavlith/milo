<script lang="ts">
    import { TreeView } from "@milo-platform/view/tree";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";

    const folders = [{ id: "inbox", title: "Inbox" }, { id: "archive", title: "Archive" }];
    let selected = $state("inbox");
    let expanded = $state(true);
</script>

<TreeView items={[{ id: "folders" }]} keyOf={(item) => item.id} isExpanded={() => expanded}>
    {#snippet header(_item, open, controls)}
        <NavigationItem label="Folders" {controls} expanded={open} onclick={() => expanded = !open} />
    {/snippet}
    {#snippet branchChildren()}
        {#each folders as folder (folder.id)}
            <NavigationItem label={folder.title} selected={selected === folder.id} onclick={() => selected = folder.id} />
        {/each}
    {/snippet}
</TreeView>

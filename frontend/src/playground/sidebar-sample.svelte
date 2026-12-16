<script lang="ts">
    import Pencil from "@lucide/svelte/icons/pencil";
    import Trash from "@lucide/svelte/icons/trash-2";
    import Folder from "@lucide/svelte/icons/folder";
    import HardDrive from "@lucide/svelte/icons/hard-drive";
    import Inbox from "@lucide/svelte/icons/inbox";
    import FileText from "@lucide/svelte/icons/file-text";
    import { SidebarTreeItem, TreeView, treeKeyboard } from "@milo-platform/view/tree";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarSection, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";

    let folders = $state([
        { id: "inbox", title: "Inbox" },
        { id: "archive", title: "An archive with a long title that truncates at the sidebar width" },
        { id: "shared", title: "Shared" },
    ]);
    let selected = $state("inbox");
    let expanded = $state(true);
    let storageOpen = $state(true);
    let rootOpen = $state(true);
    let folderOpen = $state(true);
</script>

<PrimarySidebar aria-label="Sidebar layout sample">
    <SidebarMenu>
        <li><NavigationItem label="All messages" selected={selected === "all"} count={1234} countLabel="1234 unread messages" onclick={() => selected = "all"}>
            {#snippet icon()}<Inbox aria-hidden="true" />{/snippet}
        </NavigationItem></li>
    </SidebarMenu>
    <SidebarSection label="Folders" {expanded} toggle={() => expanded = !expanded}>
        <SidebarMenu>
            {#each folders as folder (folder.id)}
                {#snippet archiveBadge()}<span title="Archived">Archived</span>{/snippet}
                <li><NavigationItem badge={folder.id === "archive" ? archiveBadge : undefined} label={folder.title} selected={selected === folder.id} onclick={() => selected = folder.id}
                    actionPolicy="overflow" overflowVisibility="hover-focus" contextMenu overflowLabel={"Actions for " + folder.title}
                    actionItems={[
                        { id: "edit", label: "Rename " + folder.title, icon: Pencil, run: () => { folder.title += " (renamed)"; } },
                        { id: "remove", label: "Remove " + folder.title, icon: Trash, destructive: true,
                            run: () => { folders = folders.filter(({ id }) => id !== folder.id); } },
                    ]}>
                    {#snippet icon()}<Folder aria-hidden="true" />{/snippet}
                </NavigationItem></li>
            {/each}
        </SidebarMenu>
        {#if !folders.length}<SidebarFeedback state="empty" message="No folders" />{/if}
    </SidebarSection>
    <SidebarSection label="Storages" expanded={storageOpen} toggle={() => storageOpen = !storageOpen}>
        <div use:treeKeyboard={false}>
            <TreeView items={[{ id: "root" }]} keyOf={item => item.id} isExpanded={() => rootOpen}>
                {#snippet header(_item, open, controls)}
                    <SidebarTreeItem label="Local files" treeControls={controls} treeExpanded={open} toggleLabel="Toggle local files"
                        toggle={() => rootOpen = !rootOpen} selected={selected === "root"} onclick={() => selected = "root"}>
                        {#snippet icon()}<HardDrive aria-hidden="true" />{/snippet}
                    </SidebarTreeItem>
                {/snippet}
                {#snippet branchChildren()}
                    <TreeView items={[{ id: "documents" }]} keyOf={item => item.id} isExpanded={() => folderOpen}>
                        {#snippet header(_item, open, controls)}
                            <SidebarTreeItem label="Documents" treeControls={controls} treeExpanded={open} toggleLabel="Toggle documents"
                                toggle={() => folderOpen = !folderOpen} selected={selected === "documents"} onclick={() => selected = "documents"}>
                                {#snippet icon()}<Folder aria-hidden="true" />{/snippet}
                            </SidebarTreeItem>
                        {/snippet}
                        {#snippet branchChildren()}
                            <SidebarTreeItem label="A deeply nested file with a long name.txt" treeControls="playground-file" treeExpanded={false}
                                expandable={false} toggleLabel="File" toggle={() => {}} selected={selected === "file"} onclick={() => selected = "file"}>
                                {#snippet icon()}<FileText aria-hidden="true" />{/snippet}
                            </SidebarTreeItem>
                        {/snippet}
                    </TreeView>
                {/snippet}
            </TreeView>
        </div>
    </SidebarSection>
</PrimarySidebar>

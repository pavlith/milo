<script lang="ts">
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import { treeKeyboard } from "@milo-platform/view/tree";
    import Folder from "@lucide/svelte/icons/folder";
    import FolderTree from "./folder-tree.svelte";
    import { cloudRoot, type DesktopClient } from "./desktop-client";
    import type { Translate } from "./i18n";

    let { root, client, t, value = $bindable(root) }: {
        root: string; client: DesktopClient; t: Translate; value?: string;
    } = $props();
    let expanded = $state.raw(new Set<string>());
    function toggle(id: string) {
        const next = new Set(expanded);
        if (!next.delete(id)) next.add(id);
        expanded = next;
    }
</script>

<nav class="drive-picker" use:treeKeyboard aria-label={t("chooseFolder")}>
    <NavigationItem label={t(root === cloudRoot ? "yandex" : "localFiles")} selected={value === root}
        onclick={() => { value = root; }}>
        {#snippet icon()}<Folder aria-hidden="true" />{/snippet}
    </NavigationItem>
    <FolderTree {client} parent={root} active={value} {expanded} {toggle} {t} refresh={0} reveal={[]} select={(id) => { value = id; }} />
</nav>

<style>
    .drive-picker { max-block-size: 15rem; overflow: auto; min-inline-size: 0; }
</style>

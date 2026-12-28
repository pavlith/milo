<script lang="ts">
    import { InteractiveTree, type TreeNode } from '@milo-platform/view/tree';
    let data = $state<TreeNode[]>([
        {
            id: 'folder',
            name: 'Folder',
            children: [
                { id: 'one', name: 'One' },
                { id: 'two', name: 'Two' },
                { id: 'three', name: 'Three' },
            ],
        },
    ]);
    let selected = $state<(string | number)[]>([]);
</script>

<section aria-label="Tree fixture">
    <InteractiveTree
        {data}
        multiSelect
        bind:selectedKeys={selected}
        expandKeys={['folder']}
        renameLabel="Rename item"
        commitRename={(item, name) => {
            item.name = name;
        }}
    />
    <output aria-label="Tree selection">{selected.join(',')}</output>
</section>

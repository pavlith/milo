<script lang="ts">
    import { FileCode, Folder, FolderOpen } from '@lucide/svelte';
    import type { WorkbenchState } from '../workbench/state.svelte';
    import type { FileKind } from './themes.svelte';
    let {
        bench,
        path,
        kind = 'file',
        language,
        size = 15,
    }: {
        bench: WorkbenchState;
        path: string;
        kind?: FileKind;
        language?: string;
        size?: number;
    } = $props();
    const url = $derived(
        bench.icons.resolve(kind, path, bench.themes.getColorTheme().uiTheme, language)
    );
</script>

{#if url}<img
        src={url}
        alt=""
        width={size}
        height={size}
        class="shrink-0"
    />{:else if kind === 'file'}<FileCode {size} />{:else if kind.endsWith('Expanded')}<FolderOpen
        {size}
    />{:else}<Folder {size} />{/if}

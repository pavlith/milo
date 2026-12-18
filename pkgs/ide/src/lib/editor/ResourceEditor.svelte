<script lang="ts">
    import type { EditorRendererProps } from '../../runtime/editors/registry';
    import type { EditorState } from './state.svelte';
    import Editor from './Editor.svelte';
    let { tab, context }: EditorRendererProps = $props();
    let state = $derived((context.session as { state: EditorState }).state);
    let group = $derived(state.groups.find(group => group.id === tab.groupId));
    let custom = $derived(state.editorView?.(tab.editorTypeId));
    let file = $derived(tab.resource ? state.document(tab.resource) : undefined);
    let editors = $derived(state.getEditors?.());
</script>
{#if editors && group}
    {#if custom && file}<custom.component bench={editors.bench} {group} {file} />
    {:else}<Editor {editors} {group} />{/if}
{/if}

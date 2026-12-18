<script lang="ts">
    import { onMount } from 'svelte';
    import type * as monaco from 'monaco-editor';
    import { loadMonaco, type Editors } from './monaco.svelte';
    import type { Group } from './group.svelte';
    import Editor from './Editor.svelte';
    let {
        editors,
        group,
        options = {},
        override,
        editorInstanceRef,
        onchange,
        class: classes = 'size-full',
    }: {
        editors?: Editors;
        group?: Group;
        options?: monaco.editor.IStandaloneEditorConstructionOptions;
        override?: monaco.editor.IEditorOverrideServices;
        editorInstanceRef?: (editor: monaco.editor.IStandaloneCodeEditor) => void;
        onchange?: (value: string) => void;
        class?: string;
    } = $props();
    let host = $state<HTMLDivElement>()!;
    let instance = $state.raw<monaco.editor.IStandaloneCodeEditor>();
    export function getEditor() {
        return editors && group ? editors.instances.get(group) : instance;
    }
    onMount(() => {
        if (editors && group) return;
        let cancelled = false;
        let release: (() => void) | undefined;
        void loadMonaco().then(monaco => {
            if (cancelled) return;
            const editor = monaco.editor.create(host, { automaticLayout: true, ...options }, override);
            instance = editor;
            const sub = editor.onDidChangeModelContent(() => onchange?.(editor.getValue()));
            editorInstanceRef?.(editor);
            release = () => { sub.dispose(); editor.dispose(); };
        });
        return () => { cancelled = true; release?.(); };
    });
    $effect(() => {
        if (!instance) return;
        const { model, value, language, ...config } = options;
        instance.updateOptions(config);
        if (model !== undefined && instance.getModel() !== model) instance.setModel(model);
        const current = instance.getModel();
        if (current && language && current.getLanguageId() !== language)
            void loadMonaco().then(monaco => { if (!current.isDisposed()) monaco.editor.setModelLanguage(current, language); });
        if (current && value !== undefined && current.getValue() !== value) current.setValue(value);
    });
</script>

{#if editors && group}<Editor {editors} {group} />{:else}<div
        bind:this={host}
        class={classes}
    ></div>{/if}

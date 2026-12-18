<script lang="ts">
    import { onMount, untrack } from 'svelte';
    import { monaco, monacoThemePolicy, type Editors } from './monaco';
    import type { Group } from './group.svelte';
    import type { Document } from '../workspace/documents';
    let { editors, group }: { editors: Editors; group: Group } = $props();
    let host: HTMLDivElement;
    let editor = $state.raw<monaco.editor.IStandaloneCodeEditor>();
    const views = untrack(() => {
        let saved = editors.viewStates.get(group);
        if (!saved) editors.viewStates.set(group, saved = new WeakMap());
        return saved;
    });
    onMount(() => {
        const instance = monaco.editor.create(host, {
            model: null,
            automaticLayout: true,
            padding: { top: 14 },
            scrollBeyondLastLine: false,
            fontFamily: "'JetBrains Mono', 'DejaVu Sans Mono', monospace",
        });
        monacoThemePolicy.refresh();
        editors.instances.set(group, instance);
        editors.bench.events.emit('mount', instance, group);
        instance.onDidFocusEditorText(() => editors.bench.editorState.focus(group));
        instance.onDidChangeCursorPosition(
            ({ position: p }) => (group.position = 'Ln ' + p.lineNumber + ', Col ' + p.column)
        );
        editor = instance;
        return () => {
            editors.instances.delete(group);
            instance.dispose();
        };
    });
    $effect(() => {
        const prefs = editors.bench.prefs;
        editor?.updateOptions({
            fontSize: prefs.fontSize,
            wordWrap: prefs.wrap ? 'on' : 'off',
            minimap: { enabled: prefs.minimap },
            ...(editors.bench.builtin.enabled('BuiltInEditorOptions')
                ? editors.bench.editorOptions
                : {}),
            readOnly: editors.bench.changing || editors.bench.editorOptions.readOnly,
        });
    });
    $effect(() => {
        const instance = editor;
        const file = group.active;
        if (!instance) return;
        if (!file) {
            instance.setModel(null);
            group.position = '';
            return;
        }
        // A rename changes the model URI even when the document object stays the same.
        void file.path;
        instance.setModel(untrack(() => editors.model(file)));
        instance.restoreViewState(views.get(file) ?? null);
        const p = instance.getPosition()!;
        group.position = 'Ln ' + p.lineNumber + ', Col ' + p.column;
        return () => {
            views.set(file, instance.saveViewState());
        };
    });
    $effect(() => {
        const target = editors.bench.editorState.target;
        if (editor && target?.group === group) {
            editor.setPosition({ lineNumber: target.line, column: target.column });
            editor.revealLineInCenter(target.line);
            editor.focus();
            editors.bench.editorState.target = undefined;
        }
    });
</script>

<div class="h-full w-full" bind:this={host}></div>

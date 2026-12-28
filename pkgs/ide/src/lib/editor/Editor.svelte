<script lang="ts">
    import { onMount, untrack } from 'svelte';
    import type * as monaco from 'monaco-editor';
    import { monacoThemePolicy, type Editors } from './monaco.svelte';
    import type { Group } from './group.svelte';
    import type { Document } from '../workspace/documents';
    let { editors, group }: { editors: Editors; group: Group } = $props();
    let activeFile = $derived(group.active);
    let host: HTMLDivElement;
    let editor = $state.raw<monaco.editor.IStandaloneCodeEditor>();
    onMount(() => {
        let cancelled = false;
        let instance: monaco.editor.IStandaloneCodeEditor | undefined;
        void editors.ready().then(monaco => {
            if (cancelled) return;
        instance = monaco.editor.create(host, {
            model: null,
            padding: { top: 14 },
            scrollBeyondLastLine: false,
            fontFamily: "'JetBrains Mono', 'DejaVu Sans Mono', monospace",
        });
        monacoThemePolicy.refresh();
        editors.instances.set(group, instance);
        editors.bench.events.emit('mount', instance, group);
        instance.onDidFocusEditorText(() => editors.bench.editorState.focus(group));
        instance.onDidChangeCursorPosition(
            ({ position: p }) => (group.position = editors.bench.prefs.t('editor.position').replace('{0}', String(p.lineNumber)).replace('{1}', String(p.column)))
        );
        editor = instance;
        }).catch(error => { if (!cancelled) editors.bench.notify(String(error)); });
        return () => {
            cancelled = true;
            if (instance) {
                editors.instances.delete(group);
                instance.dispose();
            }
        };
    });
    $effect(() => {
        const instance = editor;
        if (!instance) return;
        // Monaco's synchronous automatic layout can resize other observed panes mid-delivery.
        let frame = 0;
        const observer = new ResizeObserver(() => {
            cancelAnimationFrame(frame);
            frame = requestAnimationFrame(() => instance.layout());
        });
        observer.observe(host);
        return () => {
            observer.disconnect();
            cancelAnimationFrame(frame);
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
        const file = activeFile;
        if (!instance) return;
        if (!file) {
            instance.setModel(null);
            group.position = '';
            return;
        }
        // A rename changes the model URI even when the document object stays the same.
        void file.path;
        instance.setModel(untrack(() => editors.model(file)));
        const tab = untrack(() => editors.bench.editorState.tab(file, group));
        const context = untrack(() => tab && editors.bench.runtime.manager.context(tab.id));
        instance.restoreViewState(untrack(() => (context?.viewState as monaco.editor.ICodeEditorViewState) ?? null));
        if (editors.bench.current === group && document.activeElement === editors.bench.container)
            instance.focus();
        const saveView = () => context?.setViewState(instance.saveViewState());
        const cursor = instance.onDidChangeCursorPosition(saveView);
        const scroll = instance.onDidScrollChange(saveView);
        const p = instance.getPosition()!;
        group.position = editors.bench.prefs.t('editor.position').replace('{0}', String(p.lineNumber)).replace('{1}', String(p.column));
        return () => {
            cursor.dispose();
            scroll.dispose();
            context?.setViewState(instance.saveViewState());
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

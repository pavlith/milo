<!--
// Copyright © 2020, 2021 Anticrm Platform Contributors.
// Copyright © 2021, 2023, 2024 Hardcore Engineering Inc.
//
// Licensed under the Eclipse Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License. You may
// obtain a copy of the License at https://www.eclipse.org/legal/epl-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//
// See the License for the specific language governing permissions and
// limitations under the License.
-->
<!-- Modified for Milo: local kit, JSON ownership, abort-bound lifecycle and toolbar. -->
<script lang="ts">
    import { Editor } from "@tiptap/core";
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { validReference } from "./extensions.ts";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { connectEditor, type EditorHandle } from "@milo-platform/editor/adapter";
    import { emptyDocument, parseDocument, serializeDocument, type RichDocument } from "@milo-platform/editor/document";
    import { editorKit, checkedContent, boundedTransactions } from "./schema.ts";

    interface Props {
        content?: RichDocument;
        editable?: boolean;
        labels: Record<"editor" | "toolbar" | "bold" | "italic" | "heading" | "bullets" | "ordered" | "quote" | "code" | "table" | "addRow" | "deleteTable" | "undo" | "redo" | "invalid" | "reference" | "referenceAddress" | "referenceLabel" | "insertReference", string>;
    }

    let { content = $bindable(emptyDocument()), editable = true, labels }: Props = $props();
    let element: HTMLElement;
    let editor = $state.raw<Editor>();
    let handle = $state.raw<EditorHandle>();
    let transaction = $state(0);
    let failed = $state(false);
    let showReference = $state(false);
    let referenceAddress = $state("");
    let referenceLabel = $state("");
    let applied = "";

    // These are the adapted upstream editor methods. The host retains
    // persistence and dirty-state ownership via the bound JSON content.
    export function isEditable(): boolean { return editor?.isEditable ?? false; }
    export function getContent(): RichDocument { return handle?.getDocument() ?? parseDocument(serializeDocument(content)); }
    export function focus(): void { handle?.focus(); }
    export function setContent(newContent: RichDocument): void { content = newContent; }
    export function clear(): void { content = emptyDocument(); }

    export function insertResourceReference(uri: string, label: string): boolean {
        if (!editor?.isEditable || !validReference(uri, label)) return false;
        return editor.chain().focus().insertContent({
            type: "resourceReference",
            attrs: { uri, label },
        }).run();
    }

    function insertReference() {
        if (insertResourceReference(referenceAddress.trim(), referenceLabel.trim())) {
            referenceAddress = "";
            referenceLabel = "";
            showReference = false;
        }
    }

    onMount(() => {
        const controller = new AbortController();
        const initial = untrack(() => content);
        void connectEditor(options => {
            let instance: Editor | undefined;
            function mountDocument(document: RichDocument) {
                // Validate before destroying the current editor. Unknown
                // extension data is rejected, not silently stripped.
                const extensions = [...editorKit(), boundedTransactions(() => { failed = true; })];
                const json = checkedContent(document);
                instance?.destroy();
                instance = new Editor({
                    enableContentCheck: true,
                    element: options.element,
                    content: json,
                    editable: untrack(() => editable),
                    extensions,
                    editorProps: { attributes: { class: "milo-rich-content", tabindex: "0", role: "textbox", "aria-multiline": "true", "aria-label": untrack(() => labels.editor), spellcheck: "true" } },
                    onTransaction: () => { transaction++; },
                    onUpdate: ({ editor }) => {
                        const next: RichDocument = { version: 1, content: editor.getJSON() as RichDocument["content"] };
                        applied = serializeDocument(next);
                        failed = false;
                        options.onChange(next);
                    },
                    onContentError: ({ error }) => { throw error; },
                });
                editor = instance;
                applied = serializeDocument(document);
                failed = false;
            }
            mountDocument(options.document);
            return {
                getDocument: () => ({ version: 1, content: instance!.getJSON() as RichDocument["content"] }),
                setDocument: mountDocument,
                setEditable: value => instance?.setEditable(value),
                focus: () => { instance?.commands.focus(); },
                destroy: () => { instance?.destroy(); instance = undefined; editor = undefined; },
            };
        }, {
            element, document: initial, editable: untrack(() => editable), signal: controller.signal,
            onChange: next => { content = next; },
        }).then(value => {
            if (!controller.signal.aborted) handle = value;
        }).catch(() => {
            if (!controller.signal.aborted) failed = true;
        });
        return () => { controller.abort(); };
    });

    $effect(() => {
        if (!handle) return;
        const next = content;
        try {
            if (serializeDocument(next) !== applied) untrack(() => handle?.setDocument(next));
        } catch { failed = true; }
    });

    $effect(() => { handle?.setEditable(editable); });

    function active(name: string, attrs?: Record<string, unknown>) {
        // Selection changes update the toolbar even without content edits.
        void transaction;
        return editor?.isActive(name, attrs) ?? false;
    }
</script>

<div class="rich-editor">
    {#if editable}
        <Toolbar aria-label={labels.toolbar}>
            <Button size="sm" variant={active("bold") ? "secondary" : "ghost"} disabled={!editor} onclick={() => editor?.chain().focus().toggleBold().run()}>{labels.bold}</Button>
            <Button size="sm" variant={active("italic") ? "secondary" : "ghost"} disabled={!editor} onclick={() => editor?.chain().focus().toggleItalic().run()}>{labels.italic}</Button>
            <Button size="sm" variant={active("heading", { level: 2 }) ? "secondary" : "ghost"} disabled={!editor} onclick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}>{labels.heading}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().toggleBulletList().run()}>{labels.bullets}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().toggleOrderedList().run()}>{labels.ordered}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().toggleBlockquote().run()}>{labels.quote}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().toggleCodeBlock().run()}>{labels.code}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()}>{labels.table}</Button>
            {#if active("table")}
                <Button size="sm" variant="ghost" onclick={() => editor?.chain().focus().addRowAfter().run()}>{labels.addRow}</Button>
                <Button size="sm" variant="ghost" onclick={() => editor?.chain().focus().deleteTable().run()}>{labels.deleteTable}</Button>
            {/if}
            <Button size="sm" variant="ghost" disabled={!editor} aria-expanded={showReference} onclick={() => { showReference = !showReference; }}>{labels.reference}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().undo().run()}>{labels.undo}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().redo().run()}>{labels.redo}</Button>
        </Toolbar>
        {#if showReference}
            <div class="reference-fields">
                <label>{labels.referenceAddress}<Input bind:value={referenceAddress} placeholder="milo://owner/type/id" maxlength={419} /></label>
                <label>{labels.referenceLabel}<Input bind:value={referenceLabel} maxlength={256} /></label>
                <Button size="sm" disabled={!editor || !validReference(referenceAddress.trim(), referenceLabel.trim())} onclick={insertReference}>{labels.insertReference}</Button>
            </div>
        {/if}
    {/if}
    {#if failed}<p role="alert" class="error">{labels.invalid}</p>{/if}
    <div class="editor-surface" bind:this={element}></div>
</div>

<style>
    .rich-editor { min-width: 0; border: 1px solid var(--border); border-radius: var(--radius); }
    .rich-editor :global([role="toolbar"]) { flex-wrap: wrap; }
    .editor-surface { padding: .75rem; overflow: auto; }
    .editor-surface :global(.milo-rich-content) { min-height: 8rem; outline: none; overflow-wrap: anywhere; }
    .editor-surface :global(.milo-rich-content:focus-visible) { outline: 1px solid var(--ring); outline-offset: 3px; }
    .editor-surface :global(p) { margin: .35rem 0; }
    .editor-surface :global(h1) { font-size: 1.6em; font-weight: 650; }
    .editor-surface :global(h2) { font-size: 1.35em; font-weight: 650; }
    .editor-surface :global(h3) { font-size: 1.15em; font-weight: 600; }
    .editor-surface :global(ul) { list-style: disc; padding-inline-start: 1.5rem; }
    .editor-surface :global(ol) { list-style: decimal; padding-inline-start: 1.5rem; }
    .editor-surface :global(blockquote) { border-inline-start: 3px solid var(--border); padding-inline-start: .75rem; }
    .editor-surface :global(pre) { background: var(--muted); padding: .75rem; white-space: pre-wrap; }
    .editor-surface :global(table) { border-collapse: collapse; table-layout: fixed; width: 100%; }
    .editor-surface :global(td), .editor-surface :global(th) { border: 1px solid var(--border); min-width: 4rem; padding: .35rem; position: relative; }
    .editor-surface :global(th) { background: var(--muted); font-weight: 600; }
    .editor-surface :global(.selectedCell::after) { content: ""; position: absolute; inset: 0; background: var(--accent); opacity: .35; pointer-events: none; }
    .reference-fields { display: grid; gap: var(--milo-space-2); padding: var(--milo-space-2); border-top: 1px solid var(--border); }
    .reference-fields label { display: grid; gap: var(--milo-space-1); }
    .editor-surface :global(.milo-resource-reference) { background: var(--muted); color: var(--foreground); border: 1px solid var(--border); border-radius: var(--radius); padding-inline: .25em; }
    .error { color: var(--destructive); padding: .5rem; }
</style>

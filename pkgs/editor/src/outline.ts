import type { Editor } from "@tiptap/core";
import type { Node as PMNode } from "@tiptap/pm/model";
import { Selection } from "@tiptap/pm/state";
import { validBlockID } from "./blocks.ts";
import { TableOfContents } from "./extensions.ts";

export type OutlineHeading = { id: string | null; pos: number; level: 1 | 2 | 3; title: string };
export type OutlineLabels = { title: string; empty: string; untitled: string };
const maxOutlineHeadings = 128;

/** Derive heading references from the current document. No stored positions or
 * duplicated headings are included in the persisted ToC block. */
export function documentOutline(doc: PMNode, limit = maxOutlineHeadings): OutlineHeading[] {
    const entries: OutlineHeading[] = [];
    const bounded = Number.isSafeInteger(limit) ? Math.min(maxOutlineHeadings, Math.max(0, limit)) : 0;
    doc.descendants((node, pos) => {
        if (entries.length >= bounded) return false;
        if (node.type.name !== "heading") return true;
        const id: unknown = node.attrs.blockId;
        const level: unknown = node.attrs.level;
        if (level === 1 || level === 2 || level === 3) {
            const title = node.textBetween(0, node.content.size, " ", " ").replace(/\s+/gu, " ").trim().slice(0, 160);
            entries.push({ id: validBlockID(id) ? id : null, pos, level, title });
        }
        return false;
    });
    return entries;
}

/** Find the live position by ID; never reuse an offset from an earlier edit. */
export function navigateToHeading(editor: Pick<Editor, "state" | "view">, id: string): boolean {
    if (!validBlockID(id)) return false;
    let position: number | undefined;
    editor.state.doc.descendants((node, pos) => {
        if (node.type.name === "heading" && node.attrs.blockId === id) {
            position = pos;
            return false;
        }
        return position === undefined;
    });
    if (position === undefined) return false;
    return navigateToPosition(editor, position);
}

/** Draft headings have no persisted Block ID yet. Their position is usable only
 * while the live document still contains the exact expected heading. */
export function navigateToOutlineHeading(editor: Pick<Editor, "state" | "view">, item: OutlineHeading): boolean {
    if (item.id) return navigateToHeading(editor, item.id);
    const node = editor.state.doc.nodeAt(item.pos);
    if (!node || node.type.name !== "heading" || node.attrs.blockId != null || node.attrs.level !== item.level ||
        node.textBetween(0, node.content.size, " ", " ").replace(/\s+/gu, " ").trim().slice(0, 160) !== item.title) return false;
    return navigateToPosition(editor, item.pos);
}

function navigateToPosition(editor: Pick<Editor, "state" | "view">, position: number): boolean {
    const resolved = editor.state.doc.resolve(position + 1);
    // Expand enclosing toggle blocks so nested headings become visible.
    for (let depth = 1; depth < resolved.depth; depth++) {
        if (resolved.node(depth).type.name === "details") {
            const dom = editor.view.nodeDOM(resolved.before(depth));
            if (typeof HTMLDetailsElement !== "undefined" && dom instanceof HTMLDetailsElement) dom.open = true;
        }
    }
    const selection = Selection.near(resolved);
    editor.view.dispatch(editor.state.tr.setSelection(selection).scrollIntoView());
    editor.view.focus();
    return true;
}

export function hostedTableOfContents(labels: () => OutlineLabels) {
    return TableOfContents.extend({
        addNodeView() {
            return ({ editor, node }) => {
                const dom = document.createElement("nav");
                dom.className = "milo-toc";
                dom.contentEditable = "false";
                const heading = document.createElement("strong");
                const list = document.createElement("ol");
                list.className = "milo-toc-list";
                dom.append(heading, list);
                function refresh() {
                    const words = labels();
                    heading.textContent = words.title;
                    list.replaceChildren();
                    const entries = documentOutline(editor.state.doc);
                    if (!entries.length) {
                        const empty = document.createElement("li");
                        empty.className = "milo-toc-empty";
                        empty.textContent = words.empty;
                        list.append(empty);
                        return;
                    }
                    for (const entry of entries) {
                        const item = document.createElement("li");
                        item.className = "milo-toc-level-" + entry.level;
                        const button = document.createElement("button");
                        button.type = "button";
                        button.textContent = entry.title || words.untitled;
                        if (entry.id) button.dataset.blockId = entry.id;
                        button.addEventListener("click", event => {
                            event.preventDefault();
                            event.stopPropagation();
                            navigateToOutlineHeading(editor, entry);
                        });
                        item.append(button);
                        list.append(item);
                    }
                }
                editor.on("update", refresh);
                refresh();
                return {
                    dom,
                    update(next) {
                        if (next.type !== node.type) return false;
                        refresh();
                        return true;
                    },
                    stopEvent(event) { return event.target instanceof Element && !!event.target.closest("button"); },
                    ignoreMutation() { return true; },
                    selectNode() { dom.classList.add("ProseMirror-selectednode"); },
                    deselectNode() { dom.classList.remove("ProseMirror-selectednode"); },
                    destroy() { editor.off("update", refresh); },
                };
            };
        },
    });
}

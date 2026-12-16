import type { ChainedCommands, Editor } from "@tiptap/core";
import { closeHistory } from "@tiptap/pm/history";
import type { Attrs, Node as PMNode } from "@tiptap/pm/model";
import { NodeSelection, Selection, type EditorState } from "@tiptap/pm/state";
import { validReference, validCollectionEmbed, validBookmark, type BookmarkData } from "./extensions.ts";
import { validMathLatex } from "./math-render.ts";

export const slashGroups = ["text", "structure", "resources"] as const;
export type SlashGroup = typeof slashGroups[number];

export const slashCommands = [
    { id: "paragraph", group: "text", keywords: "paragraph text" },
    { id: "heading1", group: "text", keywords: "heading h1 title" },
    { id: "heading2", group: "text", keywords: "heading h2 subtitle" },
    { id: "heading3", group: "text", keywords: "heading h3" },
    { id: "bullets", group: "structure", keywords: "bullet list unordered" },
    { id: "taskList", group: "structure", keywords: "task checklist checkbox to do" },
    { id: "ordered", group: "structure", keywords: "numbered ordered list" },
    { id: "quote", group: "structure", keywords: "quote blockquote" },
    { id: "toggle", group: "structure", keywords: "toggle details disclosure collapse expand" },
    { id: "callout", group: "structure", keywords: "callout note aside" },
    { id: "divider", group: "structure", keywords: "divider separator horizontal rule" },
    { id: "columns", group: "structure", keywords: "columns layout split" },
    { id: "code", group: "structure", keywords: "code block" },
    { id: "table", group: "structure", keywords: "table rows columns" },
    { id: "math", group: "structure", keywords: "math equation latex formula математика уравнение формула" },
    { id: "toc", group: "structure", keywords: "toc table of contents outline headings оглавление содержание навигация" },
    { id: "reference", group: "resources", keywords: "reference link resource" },
    { id: "attachment", group: "resources", keywords: "attachment attach resource card вложение" },
    { id: "image", group: "resources", keywords: "image picture photo изображение фото" },
    { id: "file", group: "resources", keywords: "file document attachment файл" },
    { id: "bookmark", group: "resources", keywords: "bookmark website web link закладка сайт" },
    { id: "collection", group: "resources", keywords: "collection embed database коллекция коллекцию база данных" },
] as const;

export type SlashCommandID = typeof slashCommands[number]["id"];
export interface SlashMatch { from: number; to: number; query: string; key: string }

export function allowsSlashParagraph(selection: Selection): boolean {
    const { $from } = selection;
    if (!selection.empty || $from.parent.type.name !== "paragraph") return false;
    return $from.depth === 1 || ["column", "callout", "detailsContent"].includes($from.node(-1).type.name);
}

// Offsets are ProseMirror positions. The query fills a paragraph in a
// document or a container that accepts arbitrary block children.
export function matchSlash(state: Pick<EditorState, "selection">): SlashMatch | undefined {
    const { selection } = state;
    const { $from } = selection;
    if (!allowsSlashParagraph(selection) || $from.parentOffset !== $from.parent.content.size) return;
    const text = $from.parent.textBetween(0, $from.parentOffset, "\n", "\uFFFC");
    const match = /^\/([\p{L}\p{N} _-]{0,48})$/u.exec(text);
    if (!match || match[0] !== text) return;
    const from = $from.start();
    const to = $from.pos;
    return { from, to, query: match[1], key: from + ":" + to + ":" + text };
}

export function filterSlash(query: string, labels: Record<Exclude<SlashCommandID, "collection" | "attachment" | "image" | "file" | "bookmark" | "toc" | "math">, string> & { math?: string; toc?: string; collection?: string; attachment?: string; image?: string; file?: string; bookmark?: string }): SlashCommandID[] {
    const terms = query.trim().toLocaleLowerCase().split(/\s+/).filter(Boolean);
    return slashCommands.filter(item => {
        const haystack = (item.keywords + " " + (labels[item.id] ?? "")).toLocaleLowerCase();
        return terms.every(term => haystack.includes(term));
    }).map(item => item.id);
}

export function moveSlash(index: number, delta: number, count: number): number {
    return count > 0 ? ((index + delta) % count + count) % count : 0;
}

function current(editor: Editor, match: SlashMatch): boolean {
    return editor.isEditable && matchSlash(editor.state)?.key === match.key;
}

function begin(chain: ChainedCommands, match: SlashMatch): ChainedCommands {
    return chain.command(({ tr }) => { closeHistory(tr); return true; })
        .deleteRange({ from: match.from, to: match.to });
}

function commandChain(chain: ChainedCommands, match: SlashMatch, id: Exclude<SlashCommandID, "reference" | "collection" | "attachment" | "image" | "file" | "bookmark" | "toc" | "math" | "divider" | "columns" | "toggle">, blockId: unknown) {
    const commands = begin(chain, match);
    // Keep an existing text-block ID on text-type changes. A table insertion
    // replaces the draft paragraph; document-level deletion policy is D02.
    switch (id) {
        case "paragraph": return commands.setNode("paragraph", { blockId });
        case "heading1": return commands.setNode("heading", { level: 1, blockId });
        case "heading2": return commands.setNode("heading", { level: 2, blockId });
        case "heading3": return commands.setNode("heading", { level: 3, blockId });
        case "bullets": return commands.toggleBulletList();
        case "taskList": return commands.toggleTaskList();
        case "ordered": return commands.toggleOrderedList();
        case "quote": return commands.toggleBlockquote();
        case "callout": return commands.wrapIn("callout");
        case "code": return commands.setNode("codeBlock", { blockId });
        case "table": return commands.insertTable({ rows: 3, cols: 3, withHeaderRow: true });
    }
}

// Recheck the live selection rather than executing an old UI range. Dry-run
// the chain first; actual deletion and formatting share one transaction.
export function executeSlash(editor: Editor, match: SlashMatch, id: Exclude<SlashCommandID, "reference" | "collection" | "attachment" | "image" | "file" | "bookmark" | "math">): boolean {
    if (!current(editor, match)) return false;
    if (id === "divider") return insertBlockAtParagraph(editor, "horizontalRule", match);
    if (id === "columns") return insertBlockAtParagraph(editor, "columnLayout", match);
    if (id === "toggle") return insertBlockAtParagraph(editor, "details", match);
    if (id === "toc") return insertBlockAtParagraph(editor, "tableOfContents", match);
    const blockId = editor.state.selection.$from.parent.attrs.blockId ?? null;
    // Do not silently discard a persistent text block ID to create a table.
    if (id === "table" && blockId !== null) return false;
    if (!commandChain(editor.can().chain(), match, id, blockId).run()) return false;
    return commandChain(editor.chain(), match, id, blockId).run();
}

export function executeSlashReference(editor: Editor, match: SlashMatch, uri: string, label: string): boolean {
    if (!current(editor, match) || !validReference(uri, label)) return false;
    const node = { type: "resourceReference", attrs: { uri, label } };
    if (!begin(editor.can().chain(), match).insertContent(node).run()) return false;
    return begin(editor.chain(), match).insertContent(node).run();
}

// Insert at a paragraph boundary. An existing text identity is
// retained even when the slash query is the paragraph's entire content.
export function insertCollectionAtParagraph(editor: Editor, collectionId: string, viewId: string | null, match?: SlashMatch): boolean {
    if (!validCollectionEmbed(collectionId, viewId)) return false;
    return insertBlockAtParagraph(editor, "collectionEmbed", match, { collectionId, viewId });
}

export function insertResourceAttachmentAtParagraph(editor: Editor, uri: string, label: string, match?: SlashMatch): boolean {
    if (!validReference(uri, label)) return false;
    const reference = editor.state.schema.nodes.resourceReference.create({ uri, label });
    return insertBlockAtParagraph(editor, "resourceAttachment", match, undefined, reference);
}

export function insertMathBlockAtParagraph(editor: Editor, latex: string, match?: SlashMatch): boolean {
    if (!validMathLatex(latex)) return false;
    return insertBlockAtParagraph(editor, "blockMath", match, { latex });
}

export function insertBookmarkAtParagraph(editor: Editor, data: BookmarkData, match?: SlashMatch): boolean {
    if (!validBookmark(data)) return false;
    return insertBlockAtParagraph(editor, "bookmark", match, { url: data.url, title: data.title, description: data.description, siteName: data.siteName ?? "" });
}

function insertBlockAtParagraph(editor: Editor, type: "collectionEmbed" | "horizontalRule" | "columnLayout" | "details" | "resourceAttachment" | "bookmark" | "tableOfContents" | "blockMath", match?: SlashMatch, attrs?: Attrs, content?: PMNode): boolean {
    if (!editor.isEditable || (match && !current(editor, match))) return false;
    const { selection } = editor.state;
    const { $from } = selection;
    if (!allowsSlashParagraph(selection)) return false;
    const node = editor.state.schema.nodes[type].createAndFill(attrs, content);
    if (!node) return false;
    const from = $from.before(), to = $from.after();
    const before = editor.state.doc;
    const accepted = editor.commands.command(({ tr, dispatch }) => {
        if (dispatch) {
            closeHistory(tr);
            let insertion = from;
            if ($from.parent.attrs.blockId == null && (match || !$from.parent.content.size)) {
                tr.replaceWith(from, to, node);
            } else {
                if (match) tr.delete(match.from, match.to);
                insertion = tr.mapping.map(to);
                tr.insert(insertion, node);
            }
            if (type === "columnLayout" || type === "details") tr.setSelection(Selection.near(tr.doc.resolve(insertion + 1)));
            if (type === "resourceAttachment" || type === "bookmark" || type === "tableOfContents" || type === "blockMath") tr.setSelection(NodeSelection.create(tr.doc, insertion));
            tr.scrollIntoView();
        }
        return true;
    });
    return accepted && !editor.state.doc.eq(before);
}

// Native File objects only: do not interpret HTML, URLs, paths or Milo's
// internal block clipboard as file imports.
export function transferredFiles(transfer: Pick<DataTransfer, "files" | "types" | "items"> | null): File[] {
    if (!transfer || transfer.types.includes("application/x-milo-editor-blocks") ||
        transfer.types.includes("application/x-milo-editor-blocks+json")) return [];
    const files = Array.from(transfer.files);
    if (files.length) return files;
    return Array.from(transfer.items).filter(item => item.kind === "file")
        .map(item => item.getAsFile()).filter((file): file is File => file !== null);
}
export function hasExternalFiles(transfer: Pick<DataTransfer, "types"> | null): boolean {
    return !!transfer && !transfer.types.includes("application/x-milo-editor-blocks") &&
        !transfer.types.includes("application/x-milo-editor-blocks+json") && transfer.types.includes("Files");
}
export function transferredFileKind(file: Pick<File, "type">): "image" | "file" {
    return ["image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp"].includes(file.type) ? "image" : "file";
}

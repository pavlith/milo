import { Extension, Mark, Node } from "@tiptap/core";
import { Selection } from "@tiptap/pm/state";
import { addressableBlockTypes, validBlockID } from "@milo-platform/editor/blocks";
import { parseResourceRef } from "@milo-platform/plugin-ui/resource";

// IDs are a JSON/storage contract, not HTML identity. Pasted HTML must
// never import an ID belonging to the source document.
export const BlockIdentity = Extension.create({
    name: "miloBlockIdentity",
    addGlobalAttributes() {
        return [{
            types: [...addressableBlockTypes],
            attributes: {
                blockId: {
                    default: null,
                    rendered: false,
                    keepOnSplit: false,
                    parseHTML: () => null,
                },
            },
        }];
    },
});

export function validReference(uri: unknown, label: unknown): boolean {
    return typeof uri === "string" && !!parseResourceRef(uri) &&
        typeof label === "string" && label.length > 0 && label.length <= 256 &&
        label.trim() === label && !/[\u0000-\u001f\u007f-\u009f]/.test(label);
}

// Reference atoms carry an address and a display label. The label is text,
// never HTML. No href, DOM URL, network request, or host action is emitted.
// HTML clipboard import deliberately treats copied labels as plain text.
export const ResourceReference = Node.create({
    name: "resourceReference",
    group: "inline",
    inline: true,
    atom: true,
    selectable: true,
    addAttributes() {
        return {
            uri: { default: null, rendered: false },
            label: { default: null, rendered: false },
        };
    },
    parseHTML() { return []; },
    renderHTML({ node }) {
        return ["span", { class: "milo-resource-reference" }, node.attrs.label as string];
    },
    renderText({ node }) {
        return node.attrs.label as string;
    },
});

// The block reuses the inline reference atom and its host-owned live preview.
// It is not a file store, does not fetch bytes, and never imports IDs from HTML.
export type AttachmentLayout = { width: number; align: "left" | "center" | "right"; caption: string };
export function validAttachmentLayout(attrs: Record<string, unknown>): boolean {
    const { width, align, caption } = attrs;
    return (width === undefined || typeof width === "number" && Number.isInteger(width) && width >= 25 && width <= 100) &&
        (align === undefined || align === "left" || align === "center" || align === "right") &&
        (caption === undefined || typeof caption === "string" && caption.length <= 512 &&
            !/[\p{Cc}\p{Cs}]/u.test(caption));
}

export function attachmentLayout(attrs: Record<string, unknown>): AttachmentLayout {
    if (!validAttachmentLayout(attrs)) throw Error("Invalid attachment layout");
    return { width: (attrs.width ?? 100) as number, align: (attrs.align ?? "left") as AttachmentLayout["align"],
        caption: (attrs.caption ?? "") as string };
}

export const ResourceAttachment = Node.create({
    name: "resourceAttachment",
    group: "block",
    content: "resourceReference",
    atom: true,
    selectable: true,
    isolating: true,
    marks: "",
    parseHTML() { return []; },
    addAttributes() {
        return {
            width: { default: 100, rendered: false },
            align: { default: "left", rendered: false },
            caption: { default: "", rendered: false },
        };
    },
    renderHTML() { return ["div", { "data-milo-attachment": "", contenteditable: "false" }, 0]; },
    renderText({ node }) { return [node.firstChild?.attrs.label ?? "", node.attrs.caption ?? ""].filter(Boolean).join("\\n"); },
});

// Embedded collections reference the domain store; they never contain records
// or view configuration. The host resolves these IDs, not the editor.
export function validCollectionEmbed(collectionId: unknown, viewId: unknown): boolean {
    return validBlockID(collectionId) && (viewId === undefined || viewId === null || validBlockID(viewId));
}

export const CollectionEmbed = Node.create({
    name: "collectionEmbed",
    group: "block",
    atom: true,
    selectable: true,
    marks: "",
    addAttributes() {
        return {
            collectionId: { default: null, rendered: false },
            viewId: { default: null, rendered: false },
        };
    },
    // Like resource references, HTML is not a trusted identity transport.
    parseHTML() { return []; },
    renderHTML() {
        return ["div", { class: "milo-collection-embed", contenteditable: "false" }, "[Collection]"];
    },
    renderText() { return "[Collection]"; },
});

export const editorColors = ["blue", "green", "amber", "red"] as const;
export type EditorColor = typeof editorColors[number];
export const backgroundBlockTypes = ["paragraph", "heading", "codeBlock"];

export function validEditorColor(value: unknown): value is EditorColor {
    return editorColors.some(color => color === value);
}

function colorMark(name: "textColor" | "highlight", tag: "span" | "mark", attribute: string) {
    return Mark.create({
        name,
        addAttributes() { return { color: { default: null, rendered: false } }; },
        parseHTML() {
            return [{ tag: `${tag}[${attribute}]`, getAttrs: node => {
                const color = node.getAttribute(attribute);
                return validEditorColor(color) ? { color } : false;
            } }];
        },
        renderHTML({ mark }) { return [tag, { [attribute]: mark.attrs.color, "data-milo-color": mark.attrs.color }, 0]; },
    });
}

export const TextColor = colorMark("textColor", "span", "data-text-color");
export const Highlight = colorMark("highlight", "mark", "data-highlight");

export const BlockBackground = Extension.create({
    name: "miloBlockBackground",
    addGlobalAttributes() {
        return [{ types: backgroundBlockTypes, attributes: {
            background: {
                default: null,
                parseHTML(node) {
                    const color = node.getAttribute("data-block-background");
                    return validEditorColor(color) ? color : null;
                },
                renderHTML({ background }) {
                    return validEditorColor(background) ? { "data-block-background": background, "data-milo-color": background } : {};
                },
            },
        } }];
    },
});

export const Callout = Node.create({
    name: "callout",
    group: "block",
    content: "block+",
    marks: "",
    defining: true,
    parseHTML() { return [{ tag: "aside[data-milo-callout]" }]; },
    renderHTML() { return ["aside", { "data-milo-callout": "" }, 0]; },
});

export const ColumnLayout = Node.create({
    name: "columnLayout",
    group: "block",
    content: "column{2,4}",
    marks: "",
    isolating: true,
    parseHTML() { return [{ tag: "div[data-milo-columns]" }]; },
    renderHTML() { return ["div", { "data-milo-columns": "" }, 0]; },
});

export const Column = Node.create({
    name: "column",
    content: "block+",
    marks: "",
    isolating: true,
    parseHTML() { return [{ tag: "div[data-milo-column]" }]; },
    renderHTML() { return ["div", { "data-milo-column": "" }, 0]; },
});

export const Details = Node.create({
    name: "details",
    group: "block",
    content: "detailsSummary detailsContent",
    marks: "",
    isolating: true,
    parseHTML() { return [{ tag: "details" }]; },
    renderHTML() { return ["details", { "data-type": "details" }, 0]; },
    addNodeView() {
        return ({ editor }) => {
            const dom = document.createElement("details");
            dom.dataset.type = "details";
            const preventTitleClick = (event: MouseEvent) => {
                const target = event.target;
                if (editor.isEditable && target instanceof Element && target.closest("details") === dom &&
                    target.closest("[data-details-label]")) event.preventDefault();
            };
            dom.addEventListener("click", preventTitleClick);
            return {
                dom, contentDOM: dom,
                update: node => node.type === this.type,
                ignoreMutation: mutation => mutation.type === "attributes" && mutation.target === dom && mutation.attributeName === "open",
                destroy: () => dom.removeEventListener("click", preventTitleClick),
            };
        };
    },
    addKeyboardShortcuts() {
        return {
            Enter: () => {
                const { selection } = this.editor.state;
                if (!selection.empty || selection.$from.parent.type.name !== "detailsSummary") return false;
                const details = this.editor.view.nodeDOM(selection.$from.before(-1));
                if (details instanceof HTMLDetailsElement) details.open = true;
                return this.editor.commands.command(({ tr }) => {
                    tr.setSelection(Selection.near(tr.doc.resolve(selection.$from.after() + 1))).scrollIntoView();
                    return true;
                });
            },
        };
    },
});

export const DetailsSummary = Node.create<{ label?: () => string }>({
    name: "detailsSummary",
    content: "text*",
    parseHTML() {
        return [{ tag: "summary", contentElement: node => node.querySelector("[data-details-label]") ?? node }];
    },
    renderHTML({ node }) {
        const attrs = node.textContent ? {} : { "aria-label": this.options.label?.() ?? "Toggle block" };
        return ["summary", attrs, ["span", { "data-details-label": "" }, 0]];
    },
});

export const DetailsContent = Node.create({
    name: "detailsContent",
    content: "block+",
    marks: "",
    parseHTML() { return [{ tag: 'div[data-type="detailsContent"]' }]; },
    renderHTML() { return ["div", { "data-type": "detailsContent" }, 0]; },
});

export type BookmarkData = { url: string; title: string; description: string; siteName?: string };
export function validBookmark(attrs: Record<string, unknown>): boolean {
    const { url, title, description, siteName } = attrs;
    if (typeof url !== "string" || url.length > 2048 ||
        /[^\x21-\x7e]/.test(url) || /[\\<>"]/.test(url) || url.includes(String.fromCharCode(96)) ||
        /%(?![0-9a-fA-F]{2})/.test(url)) return false;
    const match = /^https?:\/\/([a-zA-Z0-9.-]+)(?::([0-9]{1,5}))?(?:[/?#].*)?$/.exec(url);
    if (!match || match[1].length > 253 ||
        !match[1].split(".").every(part => /^[a-zA-Z0-9](?:[a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$/.test(part)) ||
        (match[2] !== undefined && (+match[2] < 1 || +match[2] > 65535))) return false;
    return typeof title === "string" && title.length <= 256 && !/[\p{Cc}\p{Cs}]/u.test(title) &&
        typeof description === "string" && description.length <= 1024 && !/[\p{Cc}\p{Cs}]/u.test(description) &&
        (siteName === undefined || typeof siteName === "string" && siteName.length <= 128 && !/[\p{Cc}\p{Cs}]/u.test(siteName));
}

export const Bookmark = Node.create({
    name: "bookmark",
    group: "block",
    atom: true,
    selectable: true,
    marks: "",
    addAttributes() {
        return {
            url: { default: "", rendered: false },
            title: { default: "", rendered: false },
            description: { default: "", rendered: false },
            siteName: { default: "", rendered: false },
        };
    },
    // Never import arbitrary HTML links or emit executable anchors.
    parseHTML() { return []; },
    renderHTML({ node }) {
        return ["div", { "data-milo-bookmark": "" },
            [node.attrs.title, node.attrs.description, node.attrs.siteName, node.attrs.url].filter(Boolean).join(" · ")];
    },
    renderText({ node }) {
        return [node.attrs.title, node.attrs.description, node.attrs.siteName, node.attrs.url].filter(Boolean).join("\n");
    },
});

// A ToC is only a placeholder in the stored document. Headings are read
// from the live ProseMirror document and are never duplicated in its attrs.
export const TableOfContents = Node.create({
    name: "tableOfContents",
    group: "block",
    atom: true,
    selectable: true,
    marks: "",
    parseHTML() { return []; },
    renderHTML() {
        return ["nav", { "data-milo-toc": "", contenteditable: "false" }, "[Table of contents]"];
    },
    renderText() { return "[Table of contents]"; },
});

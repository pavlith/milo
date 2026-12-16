import type { NodeViewRenderer } from "@tiptap/core";
import { ResourceReference, ResourceAttachment, validReference, attachmentLayout } from "./extensions.ts";

export type ResourceReferenceMount = (element: HTMLElement, uri: string, label: string) => () => void;

/** Runtime presentation only: never dispatch a transaction or change attributes. */
export function referenceNodeView(mount: ResourceReferenceMount): NodeViewRenderer {
    return ({ node }) => {
        const dom = document.createElement("span");
        dom.className = "milo-resource-reference";
        dom.contentEditable = "false";
        const { uri, label } = node.attrs;
        let dispose: (() => void) | undefined;
        try {
            if (!validReference(uri, label)) throw Error("Invalid reference");
            dispose = mount(dom, uri, label);
        } catch { dom.textContent = typeof label === "string" ? label : ""; }
        return {
            dom,
            update(next) { return next.type === node.type && next.attrs.uri === uri && next.attrs.label === label; },
            selectNode() { dom.classList.add("ProseMirror-selectednode"); },
            deselectNode() { dom.classList.remove("ProseMirror-selectednode"); },
            stopEvent(event) { return event.target instanceof Element && !!event.target.closest('[data-resource-preview-trigger]'); },
            ignoreMutation() { return true; },
            destroy() { const cleanup = dispose; dispose = undefined; cleanup?.(); },
        };
    };
}
export function hostedResourceReference(mount: ResourceReferenceMount) {
    return ResourceReference.extend({ addNodeView() { return referenceNodeView(mount); } });
}

// Attachments have an atomic view of their own. The child reference remains
// the canonical JSON target, but does not mount a second inline node view.
export function attachmentNodeView(mount: ResourceReferenceMount): NodeViewRenderer {
    return ({ node }) => {
        const dom = document.createElement("div");
        dom.dataset.miloAttachment = "";
        dom.contentEditable = "false";
        const { uri, label } = node.firstChild?.attrs ?? {};
        const content = document.createElement("div");
        content.className = "milo-attachment-content";
        const caption = document.createElement("div");
        caption.className = "milo-attachment-caption";
        dom.append(content, caption);
        function applyLayout(value: typeof node) {
            const layout = attachmentLayout(value.attrs);
            dom.style.width = layout.width + "%";
            dom.style.marginLeft = layout.align === "left" ? "0" : "auto";
            dom.style.marginRight = layout.align === "right" ? "0" : "auto";
            caption.textContent = layout.caption;
            caption.hidden = !layout.caption;
        }
        applyLayout(node);
        let dispose: (() => void) | undefined;
        try {
            if (!validReference(uri, label)) throw Error("Invalid attachment");
            dispose = mount(content, uri, label);
        } catch { content.textContent = typeof label === "string" ? label : ""; }
        return {
            dom,
            update(next) {
                if (next.type !== node.type || next.firstChild?.attrs.uri !== uri || next.firstChild?.attrs.label !== label) return false;
                applyLayout(next);
                return true;
            },
            selectNode() { dom.classList.add("ProseMirror-selectednode"); },
            deselectNode() { dom.classList.remove("ProseMirror-selectednode"); },
            stopEvent(event) {
                return event.target instanceof Element && !!event.target.closest('button, input, [data-resource-preview-trigger]');
            },
            ignoreMutation() { return true; },
            destroy() { const cleanup = dispose; dispose = undefined; cleanup?.(); },
        };
    };
}

export function hostedResourceAttachment(mount: ResourceReferenceMount) {
    return ResourceAttachment.extend({ addNodeView() { return attachmentNodeView(mount); } });
}

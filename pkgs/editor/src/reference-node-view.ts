import type { NodeViewRenderer } from "@tiptap/core";
import { ResourceReference, ResourceAttachment, validReference } from "./extensions.ts";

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
        let dispose: (() => void) | undefined;
        try {
            if (!validReference(uri, label)) throw Error("Invalid attachment");
            dispose = mount(dom, uri, label);
        } catch { dom.textContent = typeof label === "string" ? label : ""; }
        return {
            dom,
            update(next) {
                return next.type === node.type && next.firstChild?.attrs.uri === uri && next.firstChild?.attrs.label === label;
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

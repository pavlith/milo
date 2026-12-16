import type { NodeViewRenderer } from "@tiptap/core";
import { CollectionEmbed, validCollectionEmbed } from "./extensions.ts";

export type CollectionEmbedTarget = { collectionId: string; viewId: string | null };
export type CollectionEmbedMount = (element: HTMLElement, target: CollectionEmbedTarget) => () => void;

// The editor owns the atomic DOM boundary and lifecycle; the host owns data,
// authorization and presentation. No document mutation is needed for refresh.
export function collectionNodeView(mount: CollectionEmbedMount): NodeViewRenderer {
    return ({ node }) => {
        const dom = document.createElement("div");
        dom.className = "milo-collection-node";
        dom.contentEditable = "false";
        const content = document.createElement("div");
        dom.append(content);
        const collectionId = node.attrs.collectionId as string;
        const viewId = (node.attrs.viewId ?? null) as string | null;
        let dispose: (() => void) | undefined;
        try {
            if (!validCollectionEmbed(collectionId, viewId)) throw Error("Invalid collection embed");
            dispose = mount(content, { collectionId, viewId });
        } catch {
            content.textContent = "[Collection]";
        }
        return {
            dom,
            update(next) {
                // A retargeted node must dispose the old host and its requests.
                return next.type === node.type && next.attrs.collectionId === collectionId &&
                    (next.attrs.viewId ?? null) === viewId;
            },
            selectNode() { dom.classList.add("ProseMirror-selectednode"); },
            deselectNode() { dom.classList.remove("ProseMirror-selectednode"); },
            stopEvent(event) { return event.target instanceof globalThis.Node && content.contains(event.target); },
            ignoreMutation() { return true; },
            destroy() {
                const cleanup = dispose;
                dispose = undefined;
                cleanup?.();
            },
        };
    };
}

export function hostedCollectionEmbed(mount: CollectionEmbedMount) {
    return CollectionEmbed.extend({
        addNodeView() { return collectionNodeView(mount); },
    });
}

import type { Ref } from "./client";
import type { RichDocument } from "@milo-platform/editor/document";

export type BlockPlacement = { index: number; replaceEmpty: boolean };
export type BlockMoveUndo = { source: Ref; destination: Ref; blockId: string; placement: BlockPlacement };

/** Capture only identities/revisions and the original position, never a body snapshot. */
export function blockMoveUndo(source: Ref, destination: Ref, blockId: string, body: RichDocument): BlockMoveUndo {
    const blocks = body.content.content ?? [];
    const index = blocks.findIndex(block => block.attrs?.blockId === blockId);
    if (index < 0) throw Error("Missing source block");
    return {
        source: { id: destination.id, revision: Math.max(source.revision, destination.revision) + 1 },
        destination: { id: source.id, revision: source.revision + 1 },
        blockId,
        placement: { index, replaceEmpty: blocks.length === 1 },
    };
}

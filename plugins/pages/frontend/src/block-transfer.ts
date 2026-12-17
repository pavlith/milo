import type { Ref, DocumentClient } from "./client";
import type { RichDocument, Node } from "@milo-platform/editor/document";

export type BlockPlacement = { index: number; replaceEmpty: boolean; path?: number[] };
export type BlockMoveUndo = { source: Ref; destination: Ref; blockId: string; placement: BlockPlacement };

/** Capture only identities/revisions and the original position, never a body snapshot. */
export function blockMoveUndo(source: Ref, destination: Ref, blockId: string, body: RichDocument): BlockMoveUndo {
    function locate(parent: Node, path: number[]): BlockPlacement | undefined {
        const blocks = parent.content ?? [];
        for (let index = 0; index < blocks.length; index++) {
            if (blocks[index].attrs?.blockId === blockId) return {
                index, replaceEmpty: blocks.length === 1 || index === 0 && ["listItem", "taskItem"].includes(parent.type),
                ...(path.length ? { path } : {}),
            };
            const nested = locate(blocks[index], [...path, index]);
            if (nested) return nested;
        }
    }
    const placement = locate(body.content, []);
    if (!placement) throw Error("Missing source block");
    return {
        source: { id: destination.id, revision: Math.max(source.revision, destination.revision) + 1 },
        destination: { id: source.id, revision: source.revision + 1 },
        blockId,
        placement,
    };
}

/** Prepare the inverse from the live donor before committing undo or redo. */
export async function reverseBlockMove(move: BlockMoveUndo, client: Pick<DocumentClient, "read" | "moveBlock">, signal: AbortSignal) {
    signal.throwIfAborted();
    const donor = await client.read(move.source.id, signal);
    signal.throwIfAborted();
    if (!donor || donor.id !== move.source.id || donor.revision !== move.source.revision) throw Error("Move history changed");
    const inverse = blockMoveUndo(move.source, move.destination, move.blockId, donor.content);
    await client.moveBlock(move.source, move.destination, move.blockId, move.placement);
    return inverse;
}

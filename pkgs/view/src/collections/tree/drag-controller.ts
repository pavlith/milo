export type TreeDropZone = "before" | "inside" | "after";
export const treeDragType = "application/x-milo-navigation-tree";
export type TreeDragItem = { id: string; revision: number; kind?: string };
export function treeDropZone(y: number, top: number, height: number): TreeDropZone {
    const fraction = (y - top) / Math.max(1, height);
    return fraction < 0.25 ? "before" : fraction > 0.75 ? "after" : "inside";
}
export function writeTreeDrag(data: DataTransfer, scope: string, item: TreeDragItem) {
    data.effectAllowed = "move";
    data.setData(treeDragType, JSON.stringify({ scope, item }));
}
export function readTreeDrag(data: DataTransfer | null, scope: string): TreeDragItem | undefined {
    try {
        const raw = data?.getData(treeDragType);
        if (!raw || raw.length > 1024) return;
        const value = JSON.parse(raw);
        const item = value.item;
        if (
            value.scope === scope &&
            typeof item?.id === "string" &&
            item.id.length <= 256 &&
            Number.isSafeInteger(item.revision) &&
            item.revision > 0
        )
            return item;
    } catch {
        /* An external drag is not an owned tree operation. */
    }
}
/** Caller owns the operation; this controller owns only gesture timing and scrolling. */
export function createTreeDragController() {
    let target = "";
    let timer: ReturnType<typeof setTimeout> | undefined;
    function cancel() {
        clearTimeout(timer);
        timer = undefined;
        target = "";
    }
    return {
        hover(id: string, expand: () => void) {
            if (id === target) return;
            cancel();
            target = id;
            timer = setTimeout(expand, 650);
        },
        scroll(element: HTMLElement | null, y: number) {
            if (!element) return;
            const bounds = element.getBoundingClientRect();
            const edge = 36;
            if (y < bounds.top + edge) element.scrollTop -= Math.ceil((bounds.top + edge - y) / 3);
            else if (y > bounds.bottom - edge) element.scrollTop += Math.ceil((y - bounds.bottom + edge) / 3);
        },
        cancel,
    };
}

export type DropPlacement = "before" | "after";

export function dropPlacement(event: DragEvent): DropPlacement {
    const rect = (event.currentTarget as Element).getBoundingClientRect();
    return event.clientY < rect.top + rect.height / 2 ? "before" : "after";
}

export function createCollectionDrag<T>() {
    let source: T | undefined;
    function end() { source = undefined; }
    return {
        start(event: DragEvent, item: T, enabled: boolean) {
            if (!enabled || !event.dataTransfer) {
                event.preventDefault();
                end();
                return;
            }
            source = item;
            event.dataTransfer.effectAllowed = "move";
            // Native HTML dragging requires a data payload in some engines.
            // Never interpret external payloads as collection items.
            event.dataTransfer.setData("text/plain", "move");
        },
        over(event: DragEvent, enabled: boolean) {
            if (!enabled || source === undefined) return;
            event.preventDefault();
            event.stopPropagation();
            if (event.dataTransfer) event.dataTransfer.dropEffect = "move";
        },
        drop(event: DragEvent, enabled: boolean, move: (item: T) => void) {
            if (!enabled || source === undefined) return;
            event.preventDefault();
            event.stopPropagation();
            const item = source;
            end();
            move(item);
        },
        end,
    };
}

import { capturePaneSizes } from './sizing';
import { findLayoutNode, parseLayoutSnapshot } from './model';
import type { ExpandedSize, LayoutSnapshot } from './model';
import {
    changeCollapsed,
    changeSize,
    changeVisibility,
    createWorkbenchLayout,
    focusRegion,
    moveLayoutNode,
    reorderLayoutChildren,
} from './operations';

/** Instance-owned reactive shell state; raw snapshots are replaced atomically. */
export class LayoutRuntime {
    private current = $state.raw<LayoutSnapshot>(createWorkbenchLayout());

    private readonly initial: LayoutSnapshot;

    constructor(initial?: LayoutSnapshot) {
        const valid = parseLayoutSnapshot(initial ?? this.current);
        if (!valid) throw Error('Invalid initial layout');
        this.current = valid;
        this.initial = parseLayoutSnapshot(valid)!;
    }

    snapshot(): LayoutSnapshot {
        return parseLayoutSnapshot(this.current)!;
    }

    isHidden(id: string): boolean {
        return findLayoutNode(this.current.root, id)?.hidden ?? true;
    }

    isVisible(id: string): boolean {
        function hidden(node: import('./model').LayoutNode, obscured = false): boolean | undefined {
            const unavailable = obscured || node.hidden || node.size.unit === 'collapsed';
            if (node.id === id) return unavailable;
            if (node.kind === 'split')
                for (const child of node.children) {
                    const result = hidden(child, unavailable);
                    if (result !== undefined) return result;
                }
        }
        return !(hidden(this.current.root) ?? true);
    }

    childIds(id: string): string[] {
        const node = findLayoutNode(this.current.root, id);
        return node?.kind === 'split' ? node.children.map((child) => child.id) : [];
    }

    private apply(next: LayoutSnapshot | null): boolean {
        if (!next) return false;
        this.current = next;
        return true;
    }

    setHidden(id: string, hidden: boolean): boolean {
        return this.apply(changeVisibility(this.current, id, hidden));
    }

    show(id: string): boolean {
        return this.setHidden(id, false);
    }

    hide(id: string): boolean {
        return this.setHidden(id, true);
    }

    toggle(id: string): boolean {
        const node = findLayoutNode(this.current.root, id);
        return node ? this.setHidden(id, !node.hidden) : false;
    }

    reorder(id: string, order: readonly string[]): boolean {
        return this.apply(reorderLayoutChildren(this.current, id, order));
    }

    collapse(id: string): boolean {
        return this.apply(changeCollapsed(this.current, id, true));
    }

    expand(id: string): boolean {
        return this.apply(changeCollapsed(this.current, id, false));
    }

    resize(id: string, size: ExpandedSize): boolean {
        return this.apply(changeSize(this.current, id, size));
    }

    captureSizes(id: string, ids: readonly string[], sizes: readonly number[], extent: number): boolean {
        return this.apply(capturePaneSizes(this.current, id, ids, sizes, extent));
    }

    focus(id: string): boolean {
        return this.apply(focusRegion(this.current, id));
    }

    move(id: string, targetId: string, index: number): boolean {
        return this.apply(moveLayoutNode(this.current, id, targetId, index));
    }

    /** Restore validates structure only; host region reconciliation is a later step. */
    restore(snapshot: unknown): boolean {
        return this.apply(parseLayoutSnapshot(snapshot));
    }

    reset(): void {
        this.current = parseLayoutSnapshot(this.initial)!;
    }
}

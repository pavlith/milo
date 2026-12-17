import { findLayoutNode, parseLayoutSnapshot } from './model';
import type { LayoutSnapshot } from './model';
import { changeVisibility, createWorkbenchLayout, reorderLayoutChildren } from './operations';

/** Instance-owned reactive shell state; raw snapshots are replaced atomically. */
export class LayoutRuntime {
    private current = $state.raw<LayoutSnapshot>(createWorkbenchLayout());

    constructor(initial?: LayoutSnapshot) {
        const valid = parseLayoutSnapshot(initial ?? this.current);
        if (!valid) throw Error('Invalid initial layout');
        this.current = valid;
    }

    snapshot(): LayoutSnapshot {
        return parseLayoutSnapshot(this.current)!;
    }

    isHidden(id: string): boolean {
        return findLayoutNode(this.current.root, id)?.hidden ?? true;
    }

    childIds(id: string): string[] {
        const node = findLayoutNode(this.current.root, id);
        return node?.kind === 'split' ? node.children.map((child) => child.id) : [];
    }

    setHidden(id: string, hidden: boolean): boolean {
        const next = changeVisibility(this.current, id, hidden);
        if (!next) return false;
        this.current = next;
        return true;
    }

    reorder(id: string, order: readonly string[]): boolean {
        const next = reorderLayoutChildren(this.current, id, order);
        if (!next) return false;
        this.current = next;
        return true;
    }
}

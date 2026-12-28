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
export type LayoutMode = 'normal' | 'focus' | 'zen';
export type LayoutPreset = 'ide' | 'document' | 'data' | 'minimal' | 'custom';
export class LayoutRuntime {
    mode = $state<LayoutMode>('normal');
    preset = $state<LayoutPreset>('ide');
    panelMaximized = $state(false);
    toggleFocusMode() {
        this.mode = this.mode === 'focus' ? 'normal' : 'focus';
    }
    toggleZenMode() {
        this.mode = this.mode === 'zen' ? 'normal' : 'zen';
    }
    applyPreset(preset: LayoutPreset) {
        if (preset === 'custom') {
            this.preset = preset;
            return;
        }
        this.reset();
        this.preset = preset;
        this.setHidden('primary-sidebar', preset === 'minimal');
        this.setHidden('secondary-sidebar', preset !== 'data');
        this.setHidden('bottom-panel', preset !== 'data');
        if (preset === 'document') this.resize('primary-sidebar', { unit: 'percent', value: 16 });
        if (preset === 'data') this.resize('bottom-panel', { unit: 'percent', value: 30 });
    }
    private current = $state.raw<LayoutSnapshot>(createWorkbenchLayout());

    private readonly initial: LayoutSnapshot;

    constructor(initial?: LayoutSnapshot) {
        const valid = parseLayoutSnapshot(initial ?? this.current);
        if (!valid) throw Error('Invalid initial layout');
        this.current = valid;
        this.initial = parseLayoutSnapshot(valid)!;
    }

    /** Transient modes never overwrite durable sizes or destroy region identities. */
    renderSnapshot(): LayoutSnapshot {
        const snapshot = this.snapshot();
        if (this.mode !== 'normal') {
            for (const id of ['primary-sidebar', 'secondary-sidebar', 'bottom-panel']) {
                const node = findLayoutNode(snapshot.root, id);
                if (node) node.hidden = true;
            }
        }
        return snapshot;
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
        const changed = this.apply(changeVisibility(this.current, id, hidden));
        if (changed && hidden && id === 'bottom-panel') this.panelMaximized = false;
        return changed;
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
        const changed = this.apply(changeCollapsed(this.current, id, true));
        if (changed && id === 'bottom-panel') this.panelMaximized = false;
        return changed;
    }

    expand(id: string): boolean {
        return this.apply(changeCollapsed(this.current, id, false));
    }

    resize(id: string, size: ExpandedSize): boolean {
        return this.apply(changeSize(this.current, id, size));
    }

    captureSizes(id: string, ids: readonly string[], sizes: readonly number[], extent: number): boolean {
        if (ids.length !== sizes.length) return false;
        let next = this.current;
        for (let index = 0; index < ids.length; index++) {
            if (
                sizes[index] === 0 &&
                ['primary-sidebar', 'secondary-sidebar', 'bottom-panel'].includes(ids[index])
            )
                next = changeCollapsed(next, ids[index], true) ?? next;
        }
        const visible = ids
            .map((key, index) => ({ key, size: sizes[index] }))
            .filter((item) => item.size !== 0);
        return this.apply(
            capturePaneSizes(
                next,
                id,
                visible.map((item) => item.key),
                visible.map((item) => item.size),
                extent
            )
        );
    }
    resetSplit(id: string) {
        const baseline = findLayoutNode(this.initial.root, id);
        if (baseline?.kind !== 'split') return;
        for (const child of baseline.children)
            this.resize(child.id, child.size.unit === 'collapsed' ? child.size.restore : child.size);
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
        this.mode = 'normal';
        this.preset = 'ide';
        this.panelMaximized = false;
        this.current = parseLayoutSnapshot(this.initial)!;
    }
}

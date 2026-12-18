import { parseLayoutSnapshot, type LayoutDirection, type LayoutNode, type LayoutSnapshot } from '../../lib/layout/model.ts';
import type { EditorGroup } from './model.ts';

const region = (id: string): LayoutNode => ({ id, kind: 'region', hidden: false, size: { unit: 'flex', value: 1 } });

/** Retain measured sizes and stable split IDs while pruning closed groups. */
export function editorTopology(groups: readonly Pick<EditorGroup, 'id'>[], snapshot?: LayoutSnapshot): LayoutSnapshot {
    if (!groups.length) throw Error('An editor workspace needs a group');
    const live = new Set(groups.map(group => group.id));
    const seen = new Set<string>();
    function prune(node: LayoutNode): LayoutNode | undefined {
        if (node.kind === 'region') {
            if (!live.has(node.id) || seen.has(node.id)) return;
            seen.add(node.id);
            return node;
        }
        const children = node.children.map(prune).filter((child): child is LayoutNode => !!child);
        if (!children.length) return;
        if (children.length === 1) return { ...children[0], size: node.size };
        return { ...node, children };
    }
    let root = snapshot && prune(snapshot.root);
    const missing = groups.filter(group => !seen.has(group.id)).map(group => region(group.id));
    if (!root && missing.length === 1) root = missing.pop();
    if (missing.length) {
        const children = [...(root ? [root] : []), ...missing];
        root = { ...region('editor-root:' + missing[0].id), kind: 'split', direction: 'horizontal', children };
    }
    return { version: 1, root: root! };
}

export function splitEditorTopology(snapshot: LayoutSnapshot, source: string, id: string, direction: LayoutDirection): LayoutSnapshot {
    function split(node: LayoutNode): LayoutNode {
        if (node.kind === 'split') return { ...node, children: node.children.map(split) };
        if (node.id !== source) return node;
        return { ...node, id: 'editor-split:' + id, kind: 'split', direction,
            children: [region(source), region(id)] };
    }
    return { version: 1, root: split(snapshot.root) };
}

/** Reject malformed/foreign topology before restoring any editor sessions. */
export function parseEditorTopology(value: unknown, ids: readonly string[]): LayoutSnapshot | undefined {
    const parsed = parseLayoutSnapshot(value);
    if (!parsed) return;
    const leaves: string[] = [];
    let invalid = false;
    function visit(node: LayoutNode) {
        if (node.hidden || node.size.unit === 'collapsed') invalid = true;
        if (node.kind === 'region') leaves.push(node.id);
        else node.children.forEach(visit);
    }
    visit(parsed.root);
    return !invalid && leaves.length === ids.length && ids.every(id => leaves.includes(id)) ? parsed : undefined;
}

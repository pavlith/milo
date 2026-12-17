import type { LayoutDirection, LayoutNode, LayoutRegion, LayoutSnapshot } from './model';

export const editorRegionId = (id: number) => `editor-group:${id}`;

/** A transient render tree; unary splits are retained for existing PaneGroup APIs.
 * EditorState owns group membership; maximization never mutates the saved shell.
 */
export function projectWorkbenchLayout(
    snapshot: LayoutSnapshot,
    editorGroups: readonly number[],
    direction: LayoutDirection,
    panelMaximized: boolean,
): LayoutNode | undefined {
    function project(node: LayoutNode): LayoutNode | undefined {
        if (node.hidden || node.size.unit === 'collapsed') return;
        if (node.kind === 'split') {
            const children = node.children.map(project).filter((child): child is LayoutNode => child !== undefined);
            return children.length ? { ...node, children } : undefined;
        }
        if (node.id !== 'editor') return node;
        if (panelMaximized) return;
        const children: LayoutRegion[] = editorGroups.map((id) => ({
            id: editorRegionId(id), kind: 'region', hidden: false, size: { unit: 'flex', value: 1 },
        }));
        return { ...node, kind: 'split', direction, children };
    }
    return project(snapshot.root);
}

/** Keep existing shell constraints until the measured sizing adapter is installed. */
export function paneOptions(node: LayoutNode, onlyChild: boolean) {
    const defaultSize = onlyChild ? 100 : node.size.unit === 'percent' ? node.size.value : undefined;
    switch (node.id) {
        case 'primary-sidebar': return { defaultSize, minSize: 12, maxSize: 45 };
        case 'secondary-sidebar': return { defaultSize, minSize: 15, maxSize: 40 };
        case 'main': return { defaultSize, minSize: 15 };
        case 'editor': return { defaultSize, minSize: 20 };
        case 'bottom-panel': return { defaultSize, minSize: 10 };
        default: return { defaultSize };
    }
}

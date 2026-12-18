import type { LayoutDirection, LayoutNode, LayoutRegion, LayoutSnapshot } from './model';

export const editorRegionId = (id: number | string) => `editor-group:${id}`;

/** A transient render tree; unary splits are retained for existing PaneGroup APIs.
 * EditorState owns group membership; maximization never mutates the saved shell.
 */
export function projectWorkbenchLayout(
    snapshot: LayoutSnapshot,
    editorGroups: readonly (number | string)[],
    direction: LayoutDirection,
    panelMaximized: boolean,
    editorSizes: Readonly<Record<string, number>> = {},
    editorTopology?: LayoutSnapshot
): LayoutNode | undefined {
    function project(node: LayoutNode): LayoutNode | undefined {
        if (node.hidden || node.size.unit === 'collapsed') return;
        if (node.kind === 'split') {
            const children = node.children
                .map(project)
                .filter((child): child is LayoutNode => child !== undefined);
            return children.length ? { ...node, children } : undefined;
        }
        if (node.id !== 'editor') return node;

        if (editorTopology) return { ...node, kind: 'split', direction,
            size: panelMaximized ? { unit: 'percent', value: 0 } : node.size,
            children: [editorTopology.root] };

        const children: LayoutRegion[] = editorGroups.map((id) => ({
            id: editorRegionId(id),
            kind: 'region',
            hidden: false,
            size: { unit: 'flex', value: editorSizes[editorRegionId(id)] ?? 1 },
        }));
        return {
            ...node,
            size: panelMaximized ? { unit: 'percent', value: 0 } : node.size,
            kind: 'split',
            direction,
            children,
        };
    }
    return project(snapshot.root);
}

/** Shell constraints; a transient zero-sized editor keeps maximized panes mounted. */
export function paneOptions(node: LayoutNode, onlyChild: boolean, siblingCount = 1) {
    const defaultSize = onlyChild ? 100 : node.size.unit === 'percent' ? node.size.value : undefined;
    switch (node.id) {
        case 'primary-sidebar':
            return { defaultSize, minSize: 12, maxSize: 45 };
        case 'secondary-sidebar':
            return { defaultSize, minSize: 15, maxSize: 40 };
        case 'main':
            return { defaultSize, minSize: 15 };
        case 'editor':
            if (node.size.unit === 'percent' && node.size.value === 0)
                return { defaultSize: 0, minSize: 0, maxSize: 0 };
            return { defaultSize, minSize: 20 };
        case 'bottom-panel':
            return { defaultSize, minSize: 10 };
        default:
            return { defaultSize, minSize: Math.min(5, 50 / siblingCount) };
    }
}

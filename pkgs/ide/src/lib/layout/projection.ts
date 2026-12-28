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
        const suppressed = node.hidden || node.size.unit === 'collapsed';
        if (suppressed) return { ...node, size: { unit: 'percent', value: 0 } };
        if (node.kind === 'split') {
            const children = node.children
                .map(project)
                .filter((child): child is LayoutNode => child !== undefined);
            return children.length ? { ...node, children } : undefined;
        }
        if (node.id !== 'editor') return node;
        if (!editorGroups.length && !editorTopology)
            return { ...node, size: panelMaximized ? { unit: 'percent', value: 0 } : node.size };

        if (editorTopology)
            return {
                ...node,
                kind: 'split',
                direction,
                size: panelMaximized ? { unit: 'percent', value: 0 } : node.size,
                children: [editorTopology.root],
            };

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
    if (node.size.unit === 'percent' && node.size.value === 0)
        return { defaultSize: 0, minSize: 0, maxSize: 0 };
    switch (node.id) {
        case 'primary-sidebar':
            return { defaultSize, minSize: 12, maxSize: 36, collapsible: true, collapsedSize: 0 };
        case 'secondary-sidebar':
            return { defaultSize, minSize: 12, maxSize: 36, collapsible: true, collapsedSize: 0 };
        case 'main':
            return { defaultSize, minSize: 15 };
        case 'editor':
            if (node.size.unit === 'percent' && node.size.value === 0)
                return { defaultSize: 0, minSize: 0, maxSize: 0 };
            return { defaultSize, minSize: 20 };
        case 'bottom-panel':
            return { defaultSize, minSize: 16, maxSize: 60, collapsible: true, collapsedSize: 0 };
        default:
            return { defaultSize, minSize: Math.min(5, 50 / siblingCount) };
    }
}

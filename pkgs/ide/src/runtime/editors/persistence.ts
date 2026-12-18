import { editorTopology, parseEditorTopology } from "./topology.ts";
import { pinnedFirst, type EditorGroup, type EditorTab, type EditorWorkspace } from "./model.ts";
import type { EditorRegistry } from "./registry.ts";

const validId = (id: unknown): id is string => typeof id === "string" && /^[a-zA-Z0-9_-]{1,80}$/.test(id);
export function asRecord(value: unknown): Record<string, unknown> {
    return value && typeof value === "object" ? (value as Record<string, unknown>) : {};
}

/** Bound host/provider view data to plain JSON; never persist live editor objects. */
export function editorViewState(value: unknown): unknown {
    if (value === undefined) return;
    try {
        const encoded = JSON.stringify(value);
        if (encoded && encoded.length <= 65536) return JSON.parse(encoded);
    } catch { /* Cyclic/non-serializable provider state is not durable. */ }
}

export function restoreEditorWorkspace(value: unknown, registry: EditorRegistry): EditorWorkspace | undefined {
    const input = asRecord(value);
    if (!Array.isArray(input.groups) || !input.groups.length) return;

    if (input.groups.length > 32) return;
    const layout = input.layout === undefined ? undefined : parseEditorTopology(input.layout, input.groups.map(row => asRecord(row).id as string));
    if (input.layout !== undefined && !layout) return;
    const groups: EditorGroup[] = [];
    const tabIds = new Set<string>();
    const singletons = new Set<string>();
    for (const row of input.groups) {
        const group = asRecord(row);
        if (!validId(group.id) || groups.some((item) => item.id === group.id) || !Array.isArray(group.tabs)) continue;

        const groupId = group.id;
        const tabs: EditorTab[] = [];
        let hasPreview = false;
        for (const raw of group.tabs) {
            const { id, resource, pinned, preview, ownerId, editorTypeId } = asRecord(raw);
            if (!validId(id) || tabIds.has(id) || typeof editorTypeId !== "string") continue;
            if (resource !== undefined && typeof resource !== "string") continue;
            const resolved = registry.resolve({ editorTypeId, resource }, true);
            if (!resolved || resolved.registration.ownerId !== ownerId) continue;
            if (singletons.has(editorTypeId)) continue;

            const isPreview: boolean =
                preview === true && pinned !== true && !hasPreview && resolved.registration.preview !== false;
            tabs.push({
                ...resolved.metadata,
                id,
                editorTypeId,
                ownerId: resolved.registration.ownerId,
                resource,
                groupId,
                pinned: pinned === true,
                preview: isPreview,
                dirty: false,
                viewState: editorViewState(asRecord(raw).viewState),
            });
            tabIds.add(id);
            if (resolved.registration.kind === "singleton") singletons.add(editorTypeId);
            hasPreview ||= isPreview;
        }

        const ordered = pinnedFirst(tabs);
        const activeId = ordered.find((tab) => tab.id === group.activeId)?.id ?? ordered[0]?.id ?? null;
        groups.push({ id: groupId, tabs: ordered, activeId });

    }

    if (!groups.length) return;
    const populated = groups.filter((group) => group.tabs.length > 0);
    const retained = populated.length ? populated : [groups[0]];
    return {
        ...(layout ? { layout: editorTopology(retained, layout) } : {}),
        groups: retained,
        focusedGroupId: retained.find((group) => group.id === input.focusedGroupId)?.id ?? retained[0].id,
    };
}

export function serializeEditorWorkspace(workspace: EditorWorkspace, registry: EditorRegistry) {
    return {
        ...(workspace.layout ? { layout: workspace.layout } : {}),
        focusedGroupId: workspace.focusedGroupId,
        groups: workspace.groups.map(({ id, activeId, tabs }) => ({
            id,
            activeId,
            tabs: tabs.flatMap(({ id, ownerId, editorTypeId, resource, pinned, preview, viewState }) => {
                const editor = registry.resolve({ editorTypeId, resource }, true);
                return editor?.registration.ownerId === ownerId
                    ? [{ id, ownerId, editorTypeId, resource, pinned, preview, viewState: editorViewState(viewState) }]
                    : [];
            }),
        })),
    };
}

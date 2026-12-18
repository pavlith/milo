/** Page-local identities prevent one workbench from resolving another's resources. */
const scopes = new WeakMap<object, string>();
const type = 'application/x-pavlith-ide-resource';
function scope(owner: object): string {
    let id = scopes.get(owner);
    if (!id) {
        id = crypto.randomUUID();
        scopes.set(owner, id);
    }
    return id;
}
export interface ResourceDrag {
    path: string;
    folder?: boolean;
    settings?: boolean;
    group?: number;
}
export function writeResourceDrag(event: DragEvent, owner: object, resource: ResourceDrag) {
    event.dataTransfer?.setData(type, JSON.stringify({ ...resource, scope: scope(owner) }));
}
export function readResourceDrag(event: DragEvent, owner: object): ResourceDrag | undefined {
    try {
        const value = JSON.parse(event.dataTransfer?.getData(type) || 'null');
        if (
            !value ||
            value.scope !== scope(owner) ||
            typeof value.path !== 'string' ||
            (value.group !== undefined && typeof value.group !== 'number') ||
            (value.folder !== undefined && typeof value.folder !== 'boolean') ||
            (value.settings !== undefined && typeof value.settings !== 'boolean')
        )
            return;
        return value;
    } catch {
        return;
    }
}
export function hasResourceDrag(event: DragEvent): boolean {
    return !!event.dataTransfer?.types.includes(type);
}

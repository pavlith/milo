import { ownedClient, resourceID, validResourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";

export const owner = "pavlith.task";
export const statuses = ["todo", "doing", "done"] as const;
export const priorities = ["low", "normal", "high"] as const;
export type BuiltinStatus = typeof statuses[number];
export type Status = string;
export type Priority = typeof priorities[number];
export type Ref = { id: string; revision: number };
export const labelColors = ["gray", "red", "orange", "green", "blue", "purple"] as const;
export type LabelColor = typeof labelColors[number];
export type Label = { id: string; name: string; color: LabelColor };
export const maxTaskLabels = 32;
export const maxTaskSelection = 64;
export const relationKinds = ["blocks", "blockedBy", "related", "contact", "mail", "drive"] as const;
export type RelationKind = typeof relationKinds[number];
export type Relation = { id: string; kind: RelationKind; target: string; title: string; status?: string };
export type RelationTarget = { id: string; name: string };
const relationCapabilities = { contact: { id: "contacts.directory", version: 1 }, mail: { id: "mail.references", version: 1 }, drive: { id: "drive.references", version: 1 } };
function externalCapability(kind: RelationKind) { return kind === "contact" || kind === "mail" || kind === "drive" ? relationCapabilities[kind] : undefined; }
function linkTitle(name: string, id: string) {
    const clean = name.replace(/\p{Cc}/gu, " ").trim() || id;
    let title = "";
    const encoder = new TextEncoder();
    for (const point of clean) { if (encoder.encode(title + point).length > 220) break; title += point; }
    return title.trim() || id;
}
export type PatchField = "status" | "priority" | "due";
export type Project = { id: string; name: string };
export const statusCategories = ["backlog", "unstarted", "started", "completed", "cancelled"] as const;
export type StatusCategory = typeof statusCategories[number];
export type StatusDefinition = { id: string; name: string; category: StatusCategory; position: number; color: string; isDefault: boolean };
export type CustomStatus = Pick<StatusDefinition, "id" | "name" | "category">;
export const builtinStatuses: StatusDefinition[] = [
    { id: "todo", name: "Todo", category: "unstarted", position: 0, color: "", isDefault: true },
    { id: "doing", name: "In progress", category: "started", position: 1, color: "", isDefault: false },
    { id: "done", name: "Done", category: "completed", position: 2, color: "", isDefault: false },
];
export function builtinStatus(id: string): id is BuiltinStatus {
    return statuses.some(value => value === id);
}
export function statusLabel(id: string, definitions: readonly StatusDefinition[], t: (key: BuiltinStatus) => string) {
    return builtinStatus(id) ? t(id) : definitions.find(value => value.id === id)?.name ?? id;
}
export function statusResource(value: string) {
    return builtinStatus(value) || validResourceID(value) ? value : "";
}
export type Task = Ref & {
    // Project identity from the store; explicit projectSelection is a write-only override.
    projectId?: string;
    labelIds: string[];
    childCount?: number;
    parent: string; title: string; notes: string; project: string; status: Status; priority: Priority; due: string; updated: number;
};
export const taskScopes = ["today", "upcoming", "overdue", "completed"] as const;
export type TaskScope = "" | typeof taskScopes[number];
export const systemResources = ["all", ...taskScopes] as const;
export type SystemResource = typeof systemResources[number];
export function isSystemResource(resource: string): resource is SystemResource {
    return systemResources.some(item => item === resource);
}
export function scopeResource(resource: string): TaskScope {
    return isSystemResource(resource) && resource !== "all" ? resource : "";
}
export function projectResource(id: string) { return "project:" + id; }
export function projectResourceID(resource: string) {
    const id = resource.startsWith("project:") ? resource.slice(8) : "";
    return validResourceID(id) ? id : "";
}
export function localDate(now = new Date()) {
    return [String(now.getFullYear()).padStart(4, "0"), String(now.getMonth() + 1).padStart(2, "0"), String(now.getDate()).padStart(2, "0")].join("-");
}
export type Filters = { rootsOnly?: boolean; scope: TaskScope; search: string; project: string; projectId?: string; labelId: string; status: "" | Status; priority: "" | Priority; sort: "title" | "due" | "priority" | "manual"; parent: string };
export const viewGroups = ["none", "status", "project", "priority"] as const;
export type ViewGroup = typeof viewGroups[number];
export type ViewConfig = Pick<Filters, "search" | "status" | "priority" | "labelId" | "sort" | "scope"> & { projectId: string; layout: "list" | "board"; groupBy: ViewGroup };
export type SavedView = Ref & { name: string; config: ViewConfig };
export function savedViewResource(id: string) { return "view:" + id; }
export function savedViewID(resource: string) {
    const id = resource.startsWith("view:") ? resource.slice(5) : "";
    return validResourceID(id) ? id : "";
}
export const filters = (): Filters => ({ scope: "", search: "", project: "", labelId: "", status: "", priority: "", sort: "due", parent: "" });

export function taskResource(resource: string): { id: string; fresh?: boolean; parent?: string; projectId?: string; today?: boolean } | undefined {
    if (validResourceID(resource)) return { id: resource };
    const [marker, id, parent = "", ...more] = resource.split(":");
    if (marker !== "new" || !validResourceID(id ?? "")) return;
    if (parent === "project" && more.length === 1 && validResourceID(more[0]))
        return { id, fresh: true, projectId: more[0] };
    if (parent === "today" && !more.length) return { id, fresh: true, today: true };
    if ((!parent || validResourceID(parent)) && !more.length) return { id, fresh: true, parent };
}

export function taskClient(transport: OwnedTransport) {
    const { query, mutate, open } = ownedClient(owner, transport);
    const ref = ({ id, revision }: Ref) => ({ id, revision });
    return {
        preferences: (signal?: AbortSignal) => query<{ layout: "list" | "board" }>("preferences", {}, signal),
        setPreferences: (layout: "list" | "board") => query<{ layout: "list" | "board" }>("preferences", { layout }),
        list: (input: Filters, after = "", signal?: AbortSignal) =>
            query<{ items: Task[]; next: string }>("list", { ...input, after, today: input.scope ? localDate() : "" }, signal),
        statusCounts: (input: Filters, signal?: AbortSignal) => query<Record<string, number>>("status-counts", { ...input, today: input.scope ? localDate() : "" }, signal),
        get: (id: string, signal?: AbortSignal) => query<Task | null>("get", { id }, signal),
        projects: () => query<string[]>("projects"),
        projectCatalog: (signal?: AbortSignal) => query<Project[]>("project-catalog", {}, signal),
        statusCatalog: (signal?: AbortSignal) => query<StatusDefinition[]>("status-catalog", {}, signal),
        createProject: (name: string) => mutate("project-create", { id: resourceID(), name }),
        renameProject: (project: Project, name: string) => mutate("project-rename", { id: project.id, expectedName: project.name, name }),
        deleteProject: (project: Project) => mutate("project-delete", project),
        createStatus: (name: string, category: StatusCategory) => mutate("status-create", { id: resourceID(), name, category }),
        editStatus: (status: StatusDefinition, name: string, category: StatusCategory) => mutate("status-edit",
            { id: status.id, name, category, expectedName: status.name, expectedCategory: status.category }),
        deleteStatus: (status: StatusDefinition) => mutate("status-delete", { id: status.id, name: status.name, category: status.category }),
        labelCatalog: (signal?: AbortSignal) => query<Label[]>("label-catalog", {}, signal),
        createLabel: (name: string, color: LabelColor) => mutate("label-create", { id: resourceID(), name, color }),
        editLabel: (label: Label, name: string, color: LabelColor) => mutate("label-edit",
            { id: label.id, name, color, expectedName: label.name, expectedColor: label.color }),
        deleteLabel: (label: Label) => mutate("label-delete", label),
        savedViews: (signal?: AbortSignal) => query<SavedView[]>("saved-views", {}, signal),
        getView: (id: string, signal?: AbortSignal) => query<SavedView | null>("get-view", { id }, signal),
        createView: async (name: string, config: ViewConfig) => {
            const id = resourceID();
            await mutate("view-save", { id, revision: 0, name, config });
            return id;
        },
        saveView: (view: SavedView, name: string, config: ViewConfig) => mutate("view-save", { ...ref(view), name, config }),
        deleteView: (view: Ref) => mutate("view-delete", ref(view)),
        save: (task: Task, projectSelection?: string) => mutate("save", { ...task, ...(projectSelection !== undefined ? { projectSelection } : {}) }),
        status: (task: Ref, status: Status) => mutate("status", { ...ref(task), status }),
        move: (task: Ref, status: string, placement: "before" | "after" | "end", anchor?: Ref) =>
            mutate("move", { ...ref(task), status, placement, anchor: anchor ? ref(anchor) : undefined }),
        patch: (tasks: readonly Ref[], field: PatchField, value: string) => mutate("patch", { tasks: tasks.map(ref), field, value }),
        quickCreate: (title: string, defaults: Partial<Pick<Task, "projectId" | "status" | "priority" | "due" | "labelIds">>) =>
            mutate("save", { ...newTask(resourceID()), ...defaults, title }),
        relations: (id: string, signal?: AbortSignal) => query<Relation[]>("relations", { id }, signal),
        async relationTargets(kind: RelationKind, search: string, signal?: AbortSignal): Promise<RelationTarget[]> {
            const capability = externalCapability(kind);
            if (!capability) {
                const page = await query<{ items: Task[] }>("list", { ...filters(), search }, signal);
                return page.items.map(item => ({ id: item.id, name: item.title }));
            }
            const api = transport.integrations;
            if (!api || !await api.available(capability, "search", signal)) throw Error("Provider unavailable");
            return api.call<RelationTarget[]>(capability, "search", { search }, signal);
        },
        addRelation: (taskId: string, kind: RelationKind, target: RelationTarget) => mutate("relation-add", { taskId, id: resourceID(), kind, target: target.id, title: linkTitle(target.name, target.id) }),
        removeRelation: (taskId: string, id: string) => mutate("relation-remove", { taskId, id }),
        async openRelation(relation: Relation) {
            const capability = externalCapability(relation.kind);
            if (!capability) { await open("open", relation.target); return; }
            const api = transport.integrations;
            if (!api || !await api.available(capability, "open") || !await api.open(capability, "open", { id: relation.target })) throw Error("Resource unavailable");
        },
        remove: (task: Ref) => mutate("delete", ref(task)),
        open: (id: string) => open("open", id),
        create: (parent = "") => open("open", "new:" + resourceID() + (parent ? ":" + parent : "")),
        createInProject: (id: string) => open("open", "new:" + resourceID() + ":project:" + id),
        createToday: () => open("open", "new:" + resourceID() + ":today"),
        browse: (resource = "all") => open("browse", resource),
    };
}
export type TaskClient = ReturnType<typeof taskClient>;

export function newTask(id: string, parent = "", project = ""): Task {
    return { id, parent, project, labelIds: [], revision: 0, title: "", notes: "", status: "todo", priority: "normal", due: "", updated: 0 };
}

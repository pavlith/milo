import { ownedClient, resourceID, validResourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";

export const owner = "pavlith.task";
export const statuses = ["todo", "doing", "done"] as const;
export const priorities = ["low", "normal", "high"] as const;
export type Status = typeof statuses[number];
export type Priority = typeof priorities[number];
export type Ref = { id: string; revision: number };
export type Project = { id: string; name: string };
export type StatusDefinition = { id: string; name: string; category: "backlog" | "unstarted" | "started" | "completed" | "cancelled"; position: number; color: string; isDefault: boolean };
export type Task = Ref & {
    // projectId is returned by the store; the existing editor saves by project name.
    projectId?: string;
    parent: string; title: string; notes: string; project: string; status: Status; priority: Priority; due: string; updated: number;
};
export type Filters = { search: string; project: string; projectId?: string; status: "" | Status; priority: "" | Priority; sort: "title" | "due" | "priority"; parent: string };
export const filters = (): Filters => ({ search: "", project: "", status: "", priority: "", sort: "due", parent: "" });

export function taskResource(resource: string): { id: string; fresh?: boolean; parent?: string } | undefined {
    if (validResourceID(resource)) return { id: resource };
    const [marker, id, parent = "", ...more] = resource.split(":");
    if (marker === "new" && validResourceID(id ?? "") && (!parent || validResourceID(parent)) && !more.length)
        return { id, fresh: true, parent };
}

export function taskClient(transport: OwnedTransport) {
    const { query, mutate, open } = ownedClient(owner, transport);
    const ref = ({ id, revision }: Ref) => ({ id, revision });
    return {
        preferences: (signal?: AbortSignal) => query<{ layout: "list" | "board" }>("preferences", {}, signal),
        setPreferences: (layout: "list" | "board") => query<{ layout: "list" | "board" }>("preferences", { layout }),
        list: (input: Filters, after = "", signal?: AbortSignal) =>
            query<{ items: Task[]; next: string }>("list", { ...input, after }, signal),
        get: (id: string, signal?: AbortSignal) => query<Task | null>("get", { id }, signal),
        projects: () => query<string[]>("projects"),
        projectCatalog: () => query<Project[]>("projectCatalog"),
        statusCatalog: () => query<StatusDefinition[]>("statusCatalog"),
        save: (task: Task) => mutate("save", task),
        status: (task: Ref, status: Status) => mutate("status", { ...ref(task), status }),
        remove: (task: Ref) => mutate("delete", ref(task)),
        open: (id: string) => open("open", id),
        create: (parent = "") => open("open", "new:" + resourceID() + (parent ? ":" + parent : "")),
        browse: (resource = "all") => open("browse", resource),
    };
}
export type TaskClient = ReturnType<typeof taskClient>;

export function newTask(id: string, parent = "", project = ""): Task {
    return { id, parent, project, revision: 0, title: "", notes: "", status: "todo", priority: "normal", due: "", updated: 0 };
}

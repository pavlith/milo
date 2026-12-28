import { defaultGraphPreferences, type GraphPreferences } from "./preferences";

const defaults = defaultGraphPreferences();
function field<K extends keyof GraphPreferences>(id: K, title: string, description?: string) {
    return { id, title, name: title, description, defaultValue: defaults[id] };
}

export const graphSections = [
    { id: "defaults", title: "graph.defaults", description: "graph.defaultsDescription", fields: [
        { ...field("depth", "knowledge.graphDepth"), options: ["1", "2", "3", "4"] },
        { ...field("direction", "knowledge.graphDirection"), options: ["knowledge.graphBoth", "knowledge.incoming", "knowledge.outgoing"] },
        field("includeRelated", "knowledge.includeRelated", "knowledge.graphSearchScope"),
    ] },
    { id: "visibility", title: "knowledge.filterVisibility", fields: [
        field("hideUnavailable", "knowledge.filterUnavailable"),
        field("hideIsolated", "knowledge.filterIsolated"),
        field("highlightSelected", "knowledge.filterHighlight"),
    ] },
    { id: "data", title: "graph.data", description: "graph.dataDescription", options: ["graph.reset"] },
] as const;

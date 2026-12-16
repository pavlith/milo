import type { EditorSession } from "@milo-platform/workbench/editors/lifecycle";
import type { GraphCanvasState } from "@milo-platform/view/graph";
import type { GraphDirection, GraphProjection, KnowledgeGraphResult, TypePresentation } from "./graph-data";
import type { RelationCatalog } from "./relation-presentation";
import { get } from "svelte/store";
import { graphPreferences } from "./preferences.ts";
import { defaultGraphFilters, type GraphFilters } from "./graph-filters.ts";

export interface GraphSession extends EditorSession {
    base?: KnowledgeGraphResult;
    graph?: GraphProjection;
    globalAfter: string;
    globalNext: string;
    globalBack: string[];
    expansions: Map<string, KnowledgeGraphResult>;
    depth: number;
    direction: GraphDirection;
    canvas?: GraphCanvasState;
    back: string[];
    forward: string[];
    selected: string;
    presentation: Map<string, TypePresentation>;
    providers: Map<string, { en: string; ru?: string }>;
    relationPresentation: RelationCatalog;
    filters: GraphFilters;
}

// The editor manager retains this state while switching between tabs.
export function createGraphSession(): GraphSession {
    const defaults = get(graphPreferences);
    return { globalAfter: "", globalNext: "", globalBack: [], selected: "", presentation: new Map(), providers: new Map(), relationPresentation: new Map(), filters: { ...defaultGraphFilters(), hideUnavailable: defaults.hideUnavailable, hideIsolated: defaults.hideIsolated, highlightSelected: defaults.highlightSelected }, expansions: new Map(), depth: defaults.depth, direction: defaults.direction, back: [], forward: [], dispose() {} };
}

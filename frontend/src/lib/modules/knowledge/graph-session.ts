import type { EditorSession } from "@milo-platform/workbench/editors/lifecycle";
import type { GraphCanvasState } from "@milo-platform/view/graph";
import type { GraphDirection, GraphProjection, KnowledgeGraphResult, TypePresentation } from "./graph-data";
import type { RelationCatalog } from "./relation-presentation";
import { defaultGraphFilters, type GraphFilters } from "./graph-filters";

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
    return { globalAfter: "", globalNext: "", globalBack: [], selected: "", presentation: new Map(), providers: new Map(), relationPresentation: new Map(), filters: defaultGraphFilters(), expansions: new Map(), depth: 2, direction: "both", back: [], forward: [], dispose() {} };
}

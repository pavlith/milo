import type { EditorSession } from "@milo-platform/workbench/editors/lifecycle";
import type { GraphCanvasState } from "@milo-platform/view/graph";
import type { GraphDirection, KnowledgeGraphResult, TypePresentation } from "./graph-data";
import type { RelationCatalog } from "./relation-presentation";

export interface GraphSession extends EditorSession {
    base?: KnowledgeGraphResult;
    graph?: KnowledgeGraphResult;
    expansions: Map<string, KnowledgeGraphResult>;
    depth: number;
    direction: GraphDirection;
    canvas?: GraphCanvasState;
    back: string[];
    forward: string[];
    selected: string;
    presentation: Map<string, TypePresentation>;
    relationPresentation: RelationCatalog;
}

// The editor manager retains this state while switching between tabs.
export function createGraphSession(): GraphSession {
    return { selected: "", presentation: new Map(), relationPresentation: new Map(), expansions: new Map(), depth: 2, direction: "both", back: [], forward: [], dispose() {} };
}

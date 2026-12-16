import type { EditorSession } from "@milo-platform/workbench/editors/lifecycle";
import type { KnowledgeGraphResult, TypePresentation } from "./graph-data";

export interface GraphSession extends EditorSession {
    graph?: KnowledgeGraphResult;
    selected: string;
    presentation: Map<string, TypePresentation>;
}

// The editor manager retains this state while switching between tabs.
export function createGraphSession(): GraphSession {
    return { selected: "", presentation: new Map(), dispose() {} };
}

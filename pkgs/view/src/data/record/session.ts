import type { DataRecord, JSONValue } from "@milo-platform/data-contract/data";
/** Caller-owned draft survives unmounting a Workbench tab. */
export interface DataExplorerSession {
    active?: DataRecord;
    creating?: boolean;
    draft?: Record<string, JSONValue>;
    dirty?: boolean;
    submit?: () => Promise<boolean>;
    reset?: () => boolean;
}

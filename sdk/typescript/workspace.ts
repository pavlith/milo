import type { PluginIntegrations } from "#integrations";
import type { DataStoreClient } from "./data";
import { BridgeError, type ActionReference } from "@milo-platform/plugin-ui";

export type LinkMetadata = { title: string; description: string; siteName: string };

export type OwnedTransport = {
    integrations?: PluginIntegrations;
    dataStore?: DataStoreClient;
    closeResource?: (editor: string, resource: string, fallback?: string) => Promise<boolean>;
    resourceStatus?: (editor: string, resource: string) => Promise<{ open: boolean; dirty: boolean }>;
    openResourceGraph?: (address: string) => Promise<boolean>;
    openExternal?: (url: string, signal?: AbortSignal) => Promise<boolean>;
    linkMetadata?: (url: string, signal?: AbortSignal) => Promise<LinkMetadata | null>;
    query: <T>(id: string, input: Record<string, unknown>, signal?: AbortSignal) => Promise<T>;
    invoke: (reference: ActionReference) => Promise<boolean>;
};

export function resourceID() {
    return Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, "0")).join("");
}

export function validResourceID(value: string) {
    return /^[0-9a-f]{32}$/.test(value);
}

export function actionJSON(payload: object, prefix: "p" | "part" = "p"): Record<string, string> {
    const parts: Record<string, string> = {};
    let block = "";
    let size = 0;
    let index = 0;
    for (const point of JSON.stringify(payload)) {
        const code = point.codePointAt(0)!;
        const bytes = code <= 0x7f ? 1 : code <= 0x7ff ? 2 : code <= 0xffff ? 3 : 4;
        if (size + bytes > 512) {
            parts[prefix + index++] = block;
            block = "";
            size = 0;
        }
        block += point;
        size += bytes;
    }
    if (index >= 16) throw new RangeError("Plugin action payload exceeds 8 KiB");
    parts[prefix + index] = block;
    return parts;
}

export function ownedClient(owner: string, transport: OwnedTransport) {
    async function invoke(operation: string, args?: Record<string, string>) {
        if (!await transport.invoke({ id: owner + "." + operation, args }))
            throw new BridgeError(-32003, "Plugin action unavailable");
    }
    return {
        invoke,
        query: <T>(operation: string, input: Record<string, unknown> = {}, signal?: AbortSignal) =>
            transport.query<T>(owner + "." + operation, input, signal),
        mutate: (operation: string, payload: object) => invoke(operation, actionJSON(payload)),
        open: (operation: string, resource: string) => invoke(operation, { resource }),
    };
}

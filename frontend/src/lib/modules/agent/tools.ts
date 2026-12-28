import {
    titleOf, validArguments, validID, type Action, type ActionRegistry, type Reference, type Translate,
} from "@pavlith/ide/runtime/actions/registry";
import type { SearchRegistry, Result } from "@pavlith/ide/runtime/search/registry";
import { agentOwner, allowsTool, maxSearchResults, type ActionInfo, type Mode, type ToolCall, type ResourceContextSelection } from "./protocol.ts";

import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
import { resourceAddress } from "../graph/discovery.ts";

export type SearchHit = { result: Result; title: string; address?: string; registration?: ReturnType<SearchRegistry["lookup"]> };
export type SearchSelection = ReadonlyMap<string, string>;
type Search = (query: string, signal: AbortSignal, selection?: SearchSelection) => Promise<{ hits: Result[]; incomplete: boolean }>;
export const modelMetadataProvider = "milo.graph.search";
export type ToolResult = { ok: boolean; status: string; results?: { handle: string; title: string; owner: string; canOpen: boolean; canContext?: boolean; dataType?: string }[]; incomplete?: boolean };
export type Proposal = {
    kind: "search" | "context" | "action" | "open";
    title: string;
    detail: string;
    shareSearch?: boolean;
    contextApproval?: ResourceContextSelection;
    run: (signal: AbortSignal, selection?: SearchSelection) => Promise<ToolResult>;
};

export function availableActions(actions: ActionRegistry, t: Translate): ActionInfo[] {
    const context = actions.context();
    return actions.list()
        .filter((action) => action.delegates?.includes(agentOwner) &&
            action.available?.(context) !== false && !action.requires?.some((flag) => !context.flags.includes(flag)))
        .slice(0, 40)
        .map((action) => ({ id: action.id, title: titleOf(action.title, t).slice(0, 512), description: action.description?.slice(0, 512) }));
}

const record = (value: unknown): value is Record<string, unknown> =>
    !!value && typeof value === "object" && !Array.isArray(value) && Object.getPrototypeOf(value) === Object.prototype;
const exact = (value: Record<string, unknown>, keys: readonly string[]) =>
    Object.keys(value).length === keys.length && keys.every((key) => Object.hasOwn(value, key));
const encoder = new TextEncoder();
const bounded = (value: unknown, limit: number): value is string =>
    typeof value === "string" && !!value.trim() && encoder.encode(value).length <= limit;

function actionProposal(
    actions: ActionRegistry, action: Readonly<Action>, ref: Reference, owner: string,
    title: string, kind: "action" | "open"
): Proposal | undefined {
    if (actions.status(ref, owner) !== "enabled") return;
    return {
        kind, title,
        detail: ref.id + (ref.args && Object.keys(ref.args).length ? "\n" + JSON.stringify(ref.args, null, 2) : ""),
        async run(signal) {
            signal.throwIfAborted();
            if (actions.lookup(ref.id) !== action || actions.status(ref, owner) !== "enabled")
                return { ok: false, status: "unavailable" };
            const ok = await actions.invoke(ref, owner, { signal });
            return { ok, status: ok ? "completed" : "not_confirmed" };
        },
    };
}

export function createToolSession(actions: ActionRegistry, searches: SearchRegistry, search: Search) {
    const results = new Map<string, SearchHit>();
    let nextHandle = 0;
    let generation = 0;
    const live = (hit: SearchHit) => !!hit.registration && searches.lookup(hit.result.provider) === hit.registration;
    return {
        reset() { results.clear(); generation++; },
        proposal(call: ToolCall, mode: Mode, t: Translate, locale: string): Proposal | undefined {
            if (!allowsTool(mode, call.function.name)) return;
            let input: unknown;
            try { input = JSON.parse(call.function.arguments); } catch { return; }
            if (!record(input)) return;
            switch (call.function.name) {
                case "search_workspace": {
                    if (!exact(input, ["query"]) || !bounded(input.query, 192)) return;
                    const query = input.query.trim();
                    const turn = generation;
                    return {
                        kind: "search", title: t("agent.search"), detail: query, shareSearch: true,
                        async run(signal, selection) {
                            const { hits, incomplete } = await search(query, signal, selection);
                            signal.throwIfAborted();
                            if (generation !== turn) return { ok: false, status: "unavailable" };
                            const found = hits.map((result) => {
                                const handle = "r" + ++nextHandle;
                                const title = (locale === "ru" ? result.titleRU || result.title : result.title).slice(0, 160);
                                const address = resourceAddress(result);
                                const registration = searches.lookup(result.provider);
                                results.set(handle, { result, title, address, registration });
                                const canOpen = mode === "agent" && !!result.action && actions.status(result.action, result.owner) === "enabled";
                                const ref = address && registration ? parseResourceRef(address) : undefined;
                                const dataType = ref?.owner === "milo.data" && (ref.type === "record" || ref.type === "collection") ? ref.type : undefined;
                                return { handle, title, ...(dataType ? { dataType } : {}), owner: result.owner, canOpen, ...(address && registration ? { canContext: true } : {}) };
                            });
                            return { ok: true, status: "searched", results: found, incomplete };
                        },
                    };
                }
                case "get_data_schema":
                case "get_data_record":
                case "get_resource_content":
                case "get_resource_context": {
                    const content = call.function.name !== "get_resource_context";
                    const kind = call.function.name === "get_data_schema" ? "collection" : call.function.name === "get_data_record" ? "record" : undefined;
                    if (!exact(input, ["handle"]) || !bounded(input.handle, 128)) return;
                    const handle = input.handle, hit = results.get(handle);
                    if (!hit?.address || !live(hit)) return;
                    const turn = generation;
                    const ref = parseResourceRef(hit.address);
                    if (kind && (ref?.owner !== "milo.data" || ref.type !== kind)) return;
                    const selected = [{ handle, address: hit.address }];
                    const seen = new Set([hit.address]);
                    // Exact current-turn search identities only, never URI or scope from the model.
                    for (const [otherHandle, other] of results) {
                        if (kind || selected.length >= maxSearchResults) break;
                        if (!other.address || !live(other) || seen.has(other.address)) continue;
                        selected.push({ handle: otherHandle, address: other.address });
                        seen.add(other.address);
                    }
                    const scope = selected.map(item => Object.freeze(item));
                    const approval = Object.freeze({ callId: call.id, handle, ...(content ? { content: true as const } : {}), scope: Object.freeze(scope) });
                    let used = false;
                    return {
                        kind: "context", title: t(content ? "agent.resourceContent" : "agent.resourceContext"),
                        detail: hit.title + "\n" + scope.map(item => item.address).join("\n"),
                        contextApproval: approval,
                        async run(signal) {
                            signal.throwIfAborted();
                            if (used || generation !== turn || scope.some(item => {
                                const current = results.get(item.handle);
                                return !current || current.address !== item.address || !live(current);
                            })) return { ok: false, status: "unavailable" };
                            used = true;
                            // The trusted native Complete request retrieves and sends the context.
                            // This marker contains no raw graph data.
                            return { ok: true, status: content ? "content_approved" : "context_approved" };
                        },
                    };
                }
                case "open_result": {
                    if (!exact(input, ["handle"]) || typeof input.handle !== "string") return;
                    const hit = results.get(input.handle);
                    const ref = hit?.result.action;
                    const action = ref && actions.lookup(ref.id);
                    if (!hit || !ref || !action) return;
                    return actionProposal(actions, action, ref, hit.result.owner,
                        hit.title + " · " + titleOf(action.title, t), "open");
                }
                case "run_action": {
                    if (!exact(input, ["id", "args"]) || typeof input.id !== "string" || !validID(input.id) ||
                        !record(input.args) || !Object.values(input.args).every((value) => typeof value === "string")) return;
                    const args = input.args as Record<string, string>;
                    if (!validArguments(args)) return;
                    const action = actions.lookup(input.id);
                    if (!action?.delegates?.includes(agentOwner)) return;
                    return actionProposal(actions, action, { id: input.id, args }, agentOwner, titleOf(action.title, t), "action");
                }
            }
        },
    };
}

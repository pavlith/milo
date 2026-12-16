import { get } from "svelte/store";
import {
    titleOf, validArguments, validID, type Action, type ActionRegistry, type Reference, type Translate,
} from "@milo-platform/workbench/actions/registry";
import type { SearchRegistry, Result } from "@milo-platform/workbench/search/registry";
import { agentOwner, allowsTool, maxSearchResults, type ActionInfo, type Mode, type ToolCall } from "./protocol.ts";

export type SearchHit = { result: Result; title: string };
export type ToolResult = { ok: boolean; status: string; results?: { handle: string; title: string; owner: string; canOpen: boolean }[]; incomplete?: boolean };
export type Proposal = {
    kind: "search" | "action" | "open";
    title: string;
    detail: string;
    shareSearch?: boolean;
    run: (signal: AbortSignal) => Promise<ToolResult>;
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

function queryWorkspace(searches: SearchRegistry, query: string, signal: AbortSignal) {
    signal.throwIfAborted();
    return new Promise<{ hits: Result[]; incomplete: boolean }>((resolve, reject) => {
        let session: ReturnType<SearchRegistry["session"]>;
        const finish = () => {
            signal.removeEventListener("abort", cancel);
            session.cancel();
        };
        const cancel = () => {
            finish();
            reject(signal.reason);
        };
        session = searches.session((groups) => {
            if (groups.some((group) => group.pending)) return;
            finish();
            resolve({ hits: groups.flatMap((group) => group.results).slice(0, maxSearchResults), incomplete: groups.some((group) => !!group.error) });
        });
        signal.addEventListener("abort", cancel, { once: true });
        session.query(query, get(searches));
    });
}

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

export function createToolSession(actions: ActionRegistry, searches: SearchRegistry) {
    const results = new Map<string, SearchHit>();
    let nextHandle = 0;
    return {
        reset() { results.clear(); nextHandle = 0; },
        proposal(call: ToolCall, mode: Mode, t: Translate, locale: string): Proposal | undefined {
            if (!allowsTool(mode, call.function.name)) return;
            let input: unknown;
            try { input = JSON.parse(call.function.arguments); } catch { return; }
            if (!record(input)) return;
            switch (call.function.name) {
                case "search_workspace": {
                    if (!exact(input, ["query"]) || !bounded(input.query, 192)) return;
                    const query = input.query.trim();
                    return {
                        kind: "search", title: t("agent.search"), detail: query, shareSearch: true,
                        async run(signal) {
                            const { hits, incomplete } = await queryWorkspace(searches, query, signal);
                            signal.throwIfAborted();
                            const found = hits.map((result) => {
                                const handle = "r" + ++nextHandle;
                                const title = (locale === "ru" ? result.titleRU || result.title : result.title).slice(0, 160);
                                results.set(handle, { result, title });
                                const canOpen = mode === "agent" && !!result.action && actions.status(result.action, result.owner) === "enabled";
                                return { handle, title, owner: result.owner, canOpen };
                            });
                            return { ok: true, status: "searched", results: found, incomplete };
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

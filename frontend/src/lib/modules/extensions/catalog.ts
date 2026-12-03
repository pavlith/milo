import type { Package } from "../../../../bindings/github.com/pavlith/milo/modules/extensions/models";

import type { Translate } from "../../i18n.ts";
import { extensionName, extensionText } from "./localization.ts";

export const extensionStates = ["active", "disabled", "activating", "failed", "incompatible"] as const;

export function filterExtensions(entries: readonly Package[], query: string, state: string, t?: Translate) {
    const terms = query.trim().toLowerCase().split(/\s+/).filter(Boolean);
    if (!terms.length && !state) return entries;
    return entries.filter((item) => {
        const { id, manifest, dictionaries, state: actual } = item;
        if (state && actual !== state) return false;
        const text = [id, manifest.name, t?.(extensionName(item)), t?.(extensionText(dictionaries, manifest.descriptionKey, manifest.description)), manifest.version, manifest.apiVersion].join(" ").toLowerCase();
        return terms.every((term) => text.includes(term));
    });
}

// One list request can be in flight. Backend invalidations during it require a
// new read, while opening the dialog and periodic checks can join that request.
export function extensionRefresh<T>(
    load: () => PromiseLike<T>,
    apply: (entries: T, current: () => boolean) => PromiseLike<void>,
    failed: (error: unknown) => void,
    signal: AbortSignal
) {
    let revision = 0;
    let pending: Promise<void> | undefined;
    return (invalidate = false) => {
        if (signal.aborted) return Promise.resolve();
        if (invalidate || !pending) revision++;
        return (pending ??= Promise.resolve().then(async () => {
            try {
                while (!signal.aborted) {
                    const request = revision;
                    const current = () => !signal.aborted && request === revision;
                    try {
                        const result = await load();
                        if (current()) await apply(result, current);
                    } catch (error) {
                        if (current()) failed(error);
                    }
                    if (request === revision) break;
                }
            } finally {
                pending = undefined;
            }
        }));
    };
}

// Native invalidations remain immediate. Poll only while a session may need
// reconciliation, or while recovering from a failed catalog read.
export function extensionPollInterval(open: boolean, hasLive: boolean, failed: boolean) {
    if (failed) return 5_000;
    return hasLive ? (open ? 5_000 : 10_000) : 0;
}

// Only the presentation-side catalog belongs to the visibility scope.
// Explicit activation/deactivation operations retain their shell lifetime.
export function createExtensionRefreshScope(
    connect: (signal: AbortSignal) => {
        refresh: (invalidate?: boolean) => Promise<void>;
        dispose: () => void;
    },
    lifetime: AbortSignal
) {
    let current: (ReturnType<typeof connect> & { controller: AbortController }) | undefined;
    function suspend() {
        const previous = current;
        current = undefined;
        previous?.controller.abort();
        previous?.dispose();
    }
    lifetime.addEventListener("abort", suspend, { once: true });
    return {
        setVisible(visible: boolean) {
            if (!visible || lifetime.aborted) {
                suspend();
                return;
            }
            if (current) return;
            const controller = new AbortController();
            current = { ...connect(controller.signal), controller };
        },
        refresh(invalidate = false) {
            return current?.refresh(invalidate) ?? Promise.resolve();
        },
    };
}

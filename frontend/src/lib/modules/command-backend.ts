import type { Reference as WireReference } from "../../../bindings/github.com/pavlith/milo/services/action/models";
import type { ContributionRegistry } from "@milo-platform/workbench/contributions";
import { actionErrorMessage } from "../platform/action-error.ts";
import type { SystemServices } from "../platform/system.ts";
import { ActionRejection, type ActionIcon, type ContextFlag, type Reference } from "@milo-platform/workbench/actions/registry";
import { connectCatalog, withSignal } from "./backend-catalog.ts";

const flags: readonly ContextFlag[] = [
    "workbench",
    "editor",
    "group",
    "multiple-groups",
    "editable",
    "command",
    "search",
    "modal",
];

export function actionReference(ref: WireReference): Reference {
    // The generated index signature is optional. The dispatcher validates all
    // keys and values again before passing the data on to a handler.
    return { id: ref.id, args: ref.args ?? undefined } as Reference;
}

export function connectCommandBackend(
    registry: ContributionRegistry,
    { actions: nativeActions, search: nativeSearch }: Pick<SystemServices, "actions" | "search">,
    error: () => void,
    iconFor?: (id: string) => ActionIcon | undefined
) {
    let disposed = false;
    const disconnect: (() => void)[] = [];
    void Promise.all([nativeActions.connect(), nativeSearch.connect()])
        .then(([actionAPI, searchAPI]) => {
            if (disposed) return;
            disconnect.push(
                connectCatalog(
                    (signal) => withSignal(signal, actionAPI.List),
                    nativeActions.onChanged,
                    ({ owner, binding, requires, delegates, icon, acceptsArguments, titleRU, ...meta }) => {
                        const known = (flag: string): flag is ContextFlag => flags.includes(flag as ContextFlag);
                        const supported =
                            requires?.every(known) !== false && (!binding?.context || known(binding.context));
                        return registry.register(
                            owner,
                            "action",
                            {
                                ...meta,
                                title: titleRU ? { en: meta.title, ru: titleRU } : meta.title,
                                binding: binding
                                    ? { ...binding, context: binding.context as ContextFlag | undefined }
                                    : undefined,
                                requires: requires?.filter(known),
                                delegates: delegates ?? undefined,
                                listed: delegates?.includes("milo.agent") ? false : undefined,
                            },
                            {
                                icon: icon ? iconFor?.(icon) : undefined,
                                available: () => supported,
                                validate: acceptsArguments ? () => true : undefined,
                                run: async (args, signal, context, owner) => {
                                    try {
                                        await withSignal(signal, () =>
                                            actionAPI.Invoke({ id: meta.id, args }, owner, [...context.flags])
                                        );
                                    } catch (error) {
                                        switch (actionErrorMessage(error)) {
                                            case "action not found":
                                                throw new ActionRejection("missing");
                                            case "action unavailable":
                                                throw new ActionRejection("unavailable");
                                            case "invalid action arguments":
                                                throw new ActionRejection("arguments");
                                            default:
                                                throw error;
                                        }
                                    }
                                },
                            }
                        );
                    },
                    error
                )
            );
            disconnect.push(
                connectCatalog(
                    (signal) => withSignal(signal, searchAPI.List),
                    nativeSearch.onChanged,
                    ({ owner, labelRU, ...meta }) =>
                        registry.register(
                            owner,
                            "searchProvider",
                            {
                                ...meta,
                                label: labelRU ? { en: meta.label, ru: labelRU } : meta.label,
                                debounceMS: 120,
                            },
                            {
                                query: async (query, limit, signal) => {
                                    if (!query) return [];
                                    const items = await withSignal(signal, () =>
                                        searchAPI.Query(meta.id, query, limit)
                                    );
                                    return (items ?? []).map(({ action, icon, ...item }) => ({
                                        ...item,
                                        action: action ? actionReference(action) : undefined,
                                        icon: icon ? iconFor?.(icon) : undefined,
                                    }));
                                },
                            }
                        ),
                    error
                )
            );
        })
        .catch(() => {
            if (!disposed) error();
        });

    return () => {
        disposed = true;
        for (const stop of disconnect.reverse()) stop();
    };
}

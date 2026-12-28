import { language } from "$lib/i18n";
import { liveResourceLinks, openResourceReference, previewResource } from "@milo-platform/plugin-ui/integrations";
import { parseResourceRef, resourceURI } from "@milo-platform/plugin-ui/resource";
import type { FieldResources } from "@milo-platform/view/data";
import type { ActionRegistry } from "@pavlith/ide/runtime/actions/registry";
import { get } from "svelte/store";
import { knowledgeResources } from "../graph/resources";
import { dataClient } from "./client";
import { dataTarget, openDataCollectionID } from "./navigation";

function providerType(provider: string) {
    if (provider.startsWith("native:")) return { owner: "milo.data", type: "record" };
    const [owner, type] = provider.split("/");
    return { owner, type };
}

export function dataFieldResources(actions: ActionRegistry, federated = false): FieldResources {
    let sources: string[] = [];
    const api = knowledgeResources(actions);
    const ru = get(language) === "ru";
    const live = liveResourceLinks(api);
    return {
        picker: {
            locale: get(language),
            labels: ru
                ? {
                      type: "Провайдер",
                      search: "Поиск",
                      find: "Найти",
                      loading: "Загрузка…",
                      failed: "Недоступно",
                      empty: "Нет записей",
                      noProviders: "Нет провайдеров",
                      retry: "Повторить",
                      cancel: "Отмена",
                  }
                : {
                      type: "Provider",
                      search: "Search",
                      find: "Find",
                      loading: "Loading…",
                      failed: "Unavailable",
                      empty: "No records",
                      noProviders: "No providers",
                      retry: "Retry",
                      cancel: "Cancel",
                  },
            discover: async (signal) => {
                const result = await dataClient.listCollections({ limit: 100 }, signal);
                while (result.next) {
                    const page = await dataClient.listCollections({ after: result.next, limit: 100 }, signal);
                    result.items.push(...page.items);
                    result.next = page.next;
                }
                const providers = await dataClient.listProviders(signal);
                sources = providers.map(p => p.id);
                return [
                    ...(federated && sources.length > 1 && sources.length <= 8
                        ? [{ value: "all", title: { en: "All providers", ru: "Все провайдеры" } }]
                        : []),
                    ...result.items
                        .filter((c) => !c.archived)
                        .map((c) => ({ value: "native:" + c.id, title: { en: c.name, ru: c.name } })),
                    ...providers.map((p) => ({ value: p.id, title: { en: p.title, ru: p.titleRU || p.title } })),
                ];
            },
            load: async (provider, search, cursor, signal) => {
                if (provider.startsWith("native:")) {
                    const collectionId = provider.slice(7);
                    const schema = await dataClient.getSchema(collectionId, signal);
                    const title = schema.fields.find((f) => f.kind === "text" || f.kind === "longtext");
                    const page = await dataClient.queryRecords(
                        {
                            collectionId,
                            query: {
                                schemaRevision: schema.collection.revision,
                                after: cursor,
                                limit: 24,
                                filter:
                                    search && title ? { op: "contains", fieldId: title.id, value: search } : undefined,
                            },
                        },
                        signal
                    );
                    return {
                        items: page.items.map((r) => ({
                            id: r.id,
                            label:
                                title && typeof r.values[title.id] === "string" ? (r.values[title.id] as string) : r.id,
                        })),
                        next: page.next ?? "",
                    };
                }
                if (!search.trim()) return { items: [], next: "" };
                const result = await dataClient.searchProviders({ ids: provider === "all" ? sources : [provider], query: search, limit: 24 }, signal);
                if (result.unavailable?.length) throw new Error("provider unavailable");
                return { items: result.items.map((r) => ({ id: provider === "all" ? resourceURI(r.ref) : r.ref.id, label: r.title })), next: "" };
            },
        },
        providerType,
        address: (provider, id) => provider === "all" ? id : resourceURI({
            ...providerType(provider),
            id: provider.startsWith("native:") ? provider.slice(7) + ":" + id : id,
        }),
        link: (address) => {
            const ref = parseResourceRef(address);
            return ref?.owner === "milo.data"
                ? {
                      label: ref.id,
                      open: () => {
                          void actions.invoke(
                              { id: openDataCollectionID, args: { collectionId: dataTarget(ref) } },
                              "milo.data"
                          );
                      },
                  }
                : {
                      label: address,
                      subscribe: live,
                      preview: (uri, signal) => previewResource(api, uri, signal),
                      open: () => {
                          if (ref) void openResourceReference(api, ref);
                      },
                  };
        },
    };
}

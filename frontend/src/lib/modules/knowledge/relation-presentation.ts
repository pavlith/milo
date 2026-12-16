import type { Package } from "../../../../bindings/github.com/pavlith/milo/services/plugins/models.ts";
import { validRelationKind } from "@milo-platform/plugin-ui/resource";
import { pluginText } from "../plugins/localization.ts";

type Text = { en: string; ru?: string };
export type RelationPresentation = { title: Text; inverseTitle: Text; family?: boolean; icon?: string };
export type RelationCatalog = Map<string, RelationPresentation>;

// The trusted native catalog contains host-validated public manifests.
// Namespace every predicate by its source owner, never the target owner.
export function readRelationTypes(packages: readonly Package[]): RelationCatalog {
    const result: RelationCatalog = new Map();
    for (const item of packages) {
        if (item.state !== "active") continue;
        for (const provider of item.manifest.capabilities?.provides ?? []) {
            if (provider.id !== "milo.knowledge.resource" || provider.version !== 1) continue;
            for (const entry of provider.relationTypes ?? []) {
                const p = entry.presentation;
                result.set(item.id + "/" + entry.kind, {
                    title: pluginText(item.dictionaries, p.titleKey, p.title),
                    inverseTitle: pluginText(item.dictionaries, p.inverseTitleKey, p.inverseTitle),
                    family: entry.family, icon: p.icon,
                });
            }
        }
    }
    return result;
}

export function relationLabel(catalog: ReadonlyMap<string, RelationPresentation>, owner: string, kind: string,
    direction: "outgoing" | "incoming", locale: string): string {
    if (!validRelationKind(kind)) return kind;
    const exact = catalog.get(owner + "/" + kind);
    let meta = exact && !exact.family ? exact : undefined;
    // Exact predicates win; then the longest matching family. A family
    // describes only kinds with a nonempty suffix and never renames their IDs.
    for (let split = kind.lastIndexOf("-"); !meta && split > 0; split = kind.lastIndexOf("-", split - 1)) {
        if (split === kind.length - 1) continue;
        const candidate = catalog.get(owner + "/" + kind.slice(0, split));
        if (candidate?.family) meta = candidate;
    }
    const label = direction === "incoming" ? meta?.inverseTitle : meta?.title;
    return (locale === "ru" ? label?.ru : undefined) || label?.en || kind;
}

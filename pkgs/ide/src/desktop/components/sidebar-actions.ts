import { titleOf, type ActionRegistry } from "../../runtime/actions/registry.ts";
import type { SidebarAction } from "../../runtime/contributions.ts";
import type { Translate } from "../../runtime/model/text.ts";

export function sidebarControls(items: readonly { owner: string; actions?: readonly SidebarAction[] }[], registry: ActionRegistry, t: Translate) {
    const context = registry.context();
    return items.flatMap(({ owner, actions }) => actions?.map((item) => ({ owner, item })) ?? [])
        .toSorted((a, b) => (a.item.order ?? 0) - (b.item.order ?? 0)).flatMap(({ owner, item }) => {
        if (item.when?.(context) === false) return [];
        const definition = registry.lookup(item.action.id);
        const title = item.title ?? definition?.title;
        if (!title) return [];
        return [{
            id: item.id,
            placement: item.placement,
            label: titleOf(title, t),
            icon: item.icon ?? definition?.icon,
            visibility: item.visibility,
            destructive: item.destructive,
            disabled: registry.status(item.action, owner, context) !== "enabled",
            run: () => { void registry.invoke(item.resolveAction?.() ?? item.action, owner); },
        }];
    });
}

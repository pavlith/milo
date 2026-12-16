import type {
    Change,
    Notification,
    Snapshot,
} from "../../../../bindings/github.com/pavlith/milo/services/notification/models";
import type { DisplayText } from "@milo-platform/workbench/model/text";

export const notificationSeverities = ["info", "success", "warning", "error"] as const;

function severityOf(value: Notification["severity"]) {
    return notificationSeverities.find(severity => severity === value) ?? "info";
}

export function notificationContent(item: Notification, sources?: ReadonlyMap<string, DisplayText>) {
    return {
        title: { en: item.title, ru: item.titleRU },
        description: item.descriptionKey || (item.description || item.descriptionRU
            ? { en: item.description || item.descriptionRU || "", ru: item.descriptionRU }
            : undefined),
        source: sources?.get(item.owner) ?? { en: item.owner === "milo" || item.owner.startsWith("milo.") ? "Milo" : item.owner },
        severity: severityOf(item.severity),
    };
}

export function filterNotifications(items: readonly Notification[], unreadOnly: boolean, severity: string) {
    const result: Notification[] = [];
    for (let index = items.length - 1; index >= 0; index--) {
        const item = items[index];
        if ((!unreadOnly || !item.read) && (!severity || severityOf(item.severity) === severity)) result.push(item);
    }
    return result;
}

export function applyNotificationChange(snapshot: Snapshot, change: Change): Snapshot {
    const items = change.cleared
        ? []
        : (snapshot.items ?? [])
              .filter(({ id }) => id !== change.removed && id !== change.added?.id)
              .map((item) =>
                  !item.read && (change.readAll || change.read === item.id) ? { ...item, read: true } : item
              );
    if (change.added) items.push(change.added);
    return { revision: change.revision, items };
}

export function notificationDelivery(
    show: (item: Notification, forget: () => void) => void,
    dismiss: (id: string) => void
) {
    const seen = new Set<string>();
    const visible = new Set<string>();

    function remember(id: string) {
        if (seen.has(id)) return false;
        seen.add(id);
        if (seen.size > 256) seen.delete(seen.values().next().value!);
        return true;
    }

    function remove(id: string) {
        if (visible.delete(id)) dismiss(id);
    }

    function dismissAll() {
        for (const id of visible) remove(id);
    }

    return {
        receive(change: Change, enabled: boolean) {
            if (change.cleared || change.readAll) dismissAll();
            if (change.removed) remove(change.removed);
            if (change.read) remove(change.read);
            const item = change.added;
            if (!item || !remember(item.id) || !enabled || item.read) return;
            if (visible.size >= 4) remove(visible.values().next().value!);
            visible.add(item.id);
            show(item, () => visible.delete(item.id));
        },
        reconcile(snapshot: Snapshot) {
            const ids = new Set<string>();
            for (const { id, read } of snapshot.items ?? []) {
                remember(id);
                if (!read) ids.add(id);
            }
            for (const id of visible) if (!ids.has(id)) remove(id);
        },
        dismissAll,
    };
}

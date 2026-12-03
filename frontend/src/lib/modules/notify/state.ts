import { t } from "$lib/i18n";
import { Events } from "@wailsio/runtime";
import { toast } from "svelte-sonner";
import { get, writable } from "svelte/store";
import { MiloNotificationChanged } from "../../../../bindings/events";
import type {
    Change,
    Notification,
    Snapshot,
} from "../../../../bindings/github.com/pavlith/milo/modules/notify/models";
import { titleOf, type ActionRegistry } from "../action/registry";
import { backendStore } from "../backend-store";
import { actionReference } from "../command-backend";
import { preference, settings, toastsID } from "../settings/state";
import { applyNotificationChange, notificationDelivery } from "./inbox";

export const notificationCenterOpen = writable(false);

export const notificationAPI = () => import("../../../../bindings/github.com/pavlith/milo/modules/notify/workbench");

export function notificationStore(actions: ActionRegistry) {
    function show(item: Notification, forget: () => void) {
        const first = item.actions?.find((ref) => actions.status(actionReference(ref), item.owner) === "enabled");
        const action = first && actions.lookup(first.id);
        const options = {
            id: item.id,
            description: item.description,
            onAutoClose: forget,
            onDismiss: forget,
            action:
                action && first
                    ? {
                          label: titleOf(action.title, get(t)),
                          onClick: () => {
                              void actions.invoke(actionReference(first), item.owner);
                          },
                      }
                    : undefined,
        };
        switch (item.severity) {
            case "success":
                toast.success(item.title, options);
                break;
            case "warning":
                toast.warning(item.title, options);
                break;
            case "error":
                toast.error(item.title, options);
                break;
            default:
                toast.info(item.title, options);
        }
    }

    const delivery = notificationDelivery(show, (id) => toast.dismiss(id));
    const notifications = backendStore<Snapshot, Change>(
        async () => {
            const api = await notificationAPI();
            return {
                load: api.List,
                listen: (receive) => Events.On(MiloNotificationChanged, ({ data }) => receive(data)),
            };
        },
        applyNotificationChange,
        (change) => {
            const state = get(settings);
            delivery.receive(change, state.status === "ready" && (preference(state, toastsID)?.value.enabled ?? true));
        }
    );

    const unsubscribeInbox = notifications.subscribe((state) => {
        if (state.status === "ready") delivery.reconcile(state.value);
    });
    const unsubscribeSettings = settings.subscribe((state) => {
        if (preference(state, toastsID)?.value.enabled === false) delivery.dismissAll();
    });

    return {
        notifications,
        dispose: () => {
            unsubscribeInbox();
            unsubscribeSettings();
            delivery.dismissAll();
        },
    };
}

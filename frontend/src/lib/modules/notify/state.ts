import type { SystemServices } from "$lib/platform/system";
import type { MobileLifecycle } from "$lib/platform/types";
import type { Component } from "svelte";
import { toast } from "svelte-sonner";
import { get } from "svelte/store";
import type { Notification } from "../../../../bindings/github.com/pavlith/milo/services/notification/models";
import type { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import { projectService } from "../backend-store";
import { actionReference } from "../command-backend";
import { preference, toastsID, type createSettingsState } from "../settings/state";
import { applyNotificationChange, notificationDelivery } from "./inbox";
import ToastText from "./toast-text.svelte";

export function notificationStore(
    actions: ActionRegistry,
    service: SystemServices["notify"],
    settings: ReturnType<typeof createSettingsState>["settings"],
    presentation?: MobileLifecycle
) {
    function show(item: Notification, forget: () => void) {
        const first = item.actions?.find((ref) => actions.status(actionReference(ref), item.owner) === "enabled");
        const action = first && actions.lookup(first.id);
        const title: Component = (anchor) => ToastText(anchor, { text: { en: item.title, ru: item.titleRU } });
        const { description, descriptionKey, descriptionRU } = item;
        const options = {
            id: item.id,
            description: description
                ? (anchor: Parameters<Component>[0]) =>
                      ToastText(anchor, { text: descriptionKey || { en: description, ru: descriptionRU } })
                : undefined,
            onAutoClose: forget,
            onDismiss: forget,
            action:
                action && first
                    ? (anchor: Parameters<Component>[0]) =>
                          ToastText(anchor, {
                              text: action.title,
                              onclick: () => {
                                  void actions.invoke(actionReference(first), item.owner);
                                  toast.dismiss(item.id);
                              },
                          })
                    : undefined,
        };
        switch (item.severity) {
            case "success":
                toast.success(title, options);
                break;
            case "warning":
                toast.warning(title, options);
                break;
            case "error":
                toast.error(title, options);
                break;
            default:
                toast.info(title, options);
        }
    }

    const delivery = notificationDelivery(show, (id) => toast.dismiss(id));
    const notifications = projectService(
        service,
        applyNotificationChange,
        (change) => {
            const state = get(settings);
            delivery.receive(change, state.status === "ready" && (preference(state, toastsID)?.value.enabled ?? true));
        },
        0,
        presentation
    );

    const offVisibility = presentation?.visible.subscribe((visible) => {
        if (!visible) delivery.dismissAll();
    });
    const unsubscribeInbox = notifications.subscribe((state) => {
        if (state.status === "ready") delivery.reconcile(state.value);
    });
    const unsubscribeSettings = settings.subscribe((state) => {
        if (preference(state, toastsID)?.value.enabled === false) delivery.dismissAll();
    });

    return {
        notifications,
        dispose: () => {
            offVisibility?.();
            unsubscribeInbox();
            unsubscribeSettings();
            delivery.dismissAll();
        },
    };
}

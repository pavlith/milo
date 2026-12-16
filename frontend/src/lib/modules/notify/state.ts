import type { SystemServices } from "$lib/platform/system";
import type { MobileLifecycle } from "$lib/platform/types";
import type { Component } from "svelte";
import { toast } from "svelte-sonner";
import { get, type Readable } from "svelte/store";
import type { ActionRef, Notification } from "../../../../bindings/github.com/pavlith/milo/services/notification/models";
import type { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import type { DisplayText } from "@milo-platform/workbench/model/text";
import { projectService } from "../backend-store";
import { actionReference } from "../command-backend";
import { preference, toastsID, type createSettingsState } from "../settings/state";
import { applyNotificationChange, notificationContent, notificationDelivery } from "./inbox";
import ToastText from "./toast-text.svelte";

export function notificationStore(
    actions: ActionRegistry,
    service: SystemServices["notify"],
    settings: ReturnType<typeof createSettingsState>["settings"],
    presentation?: MobileLifecycle,
    sources?: Readable<ReadonlyMap<string, DisplayText>>
) {
    async function openNotificationAction(item: Notification, ref: ActionRef) {
        const opened = await actions.invoke(actionReference(ref), item.owner);
        if (!opened) return;
        toast.dismiss(item.id);
        if (!item.read) {
            const api = await service.connect();
            await api.MarkRead(item.id);
        }
    }

    function show(item: Notification, forget: () => void) {
        const first = item.actions?.find((ref) => actions.status(actionReference(ref), item.owner) === "enabled");
        const action = first && actions.lookup(first.id);
        const { title: message, description, source, severity } = notificationContent(item, sources && get(sources));
        const title: Component = (anchor) => ToastText(anchor, { text: message });
        const options = {
            id: item.id,
            description: description || sources
                ? (anchor: Parameters<Component>[0]) =>
                      ToastText(anchor, { text: description, source: sources && source })
                : undefined,
            onAutoClose: forget,
            onDismiss: forget,
            action:
                action && first
                    ? (anchor: Parameters<Component>[0]) =>
                          ToastText(anchor, {
                              text: action.title,
                              onclick: () => {
                                  if (sources) void openNotificationAction(item, first).catch(() => {});
                                  else {
                                      void actions.invoke(actionReference(first), item.owner);
                                      toast.dismiss(item.id);
                                  }
                              },
                          })
                    : undefined,
        };
        switch (severity) {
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
        openNotificationAction,
        dispose: () => {
            offVisibility?.();
            unsubscribeInbox();
            unsubscribeSettings();
            delivery.dismissAll();
        },
    };
}

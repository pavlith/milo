import { provideUILabels } from "@milo-platform/ui/labels";
import { derived } from "svelte/store";
import { t } from "../i18n";

export function provideWorkbenchUILabels(): void {
    provideUILabels(derived(t, (translate) => ({
        close: translate("system.close"),
        commandTitle: translate("workbench.command"),
        commandDescription: translate("workbench.command.description"),
        notificationTitle: translate("notify.title"),
        notificationDismiss: translate("notify.dismiss"),
    })));
}

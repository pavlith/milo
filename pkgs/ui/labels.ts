import { getContext, setContext } from "svelte";
import { readable, type Readable } from "svelte/store";

export interface UILabels {
    close: string;
    commandTitle: string;
    commandDescription: string;
    notificationTitle: string;
    notificationDismiss: string;
}

const key = Symbol("milo.ui.labels");
const fallback = readable<UILabels>({
    close: "Close",
    commandTitle: "Command Center",
    commandDescription: "Search and run commands",
    notificationTitle: "Notifications",
    notificationDismiss: "Dismiss",
});

export function provideUILabels(labels: Readable<UILabels>): void {
    setContext(key, labels);
}

export function useUILabels(): Readable<UILabels> {
    return getContext<Readable<UILabels> | undefined>(key) ?? fallback;
}

import type { PluginIntegrations } from "@milo-platform/plugin-ui/integrations";

export type ContactRecipient = { id: string; name: string; email: string };
const recipients = { id: "contacts.recipients", version: 1 };

export function contactRecipients(api: PluginIntegrations) {
    return {
        available: (operation = "search") => api.available(recipients, operation),
        search: (search: string, signal?: AbortSignal) => api.call<ContactRecipient[]>(recipients, "search", { search }, signal),
        find: (email: string, signal?:AbortSignal) => api.call<ContactRecipient[]>(recipients, "find", { email },signal),
        open: (email: string, id?:string) => api.open(recipients, "open", { email, ...(id ? {id} : {}) }),
        add: (name: string, email: string) => api.open(recipients, "add", { name, email }),
    };
}
export type ContactRecipients = ReturnType<typeof contactRecipients>;

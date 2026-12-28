import { Bot, History, Settings } from "@lucide/svelte";
import { historyVisible } from "./chat-history";
import { createContext } from "svelte";
import type { ContributionRegistry } from "@pavlith/ide/runtime/contributions";

export const agentViewID = "milo.agent.view";
export const agentActivityID = "milo.agent.activity";
export const agentOpenID = "milo.agent.open";
export const agentNewChatID = "milo.agent.new-chat";
const agentSettingsID = "milo.agent.settings";
const agentHistoryID = "milo.agent.history";
export const agentSettingsPageID = "milo.agent.providers";
export const [useAgentRegistry, provideAgentRegistry] = createContext<ContributionRegistry>();

export function registerAgent(registry: ContributionRegistry, open: () => void, openSettings: () => void) {
    return registry.activate("milo.agent", (add) => {
        add("settingsPage", { id: agentSettingsPageID, category: "core", order: 10, title: "agent.title", pluginName: "agent.title", description: "agent.providerDescription",
            sections: [{ id: "providers", title: "agent.providers", fields: [
                { id: "provider", title: "agent.provider", options: ["agent.chatgptPlan", "agent.apiProvider"] },
                { id: "account", title: "agent.account", options: ["agent.continueChatGPT", "agent.signOut"] },
                { id: "model", title: "agent.model" },
            ] }] }, {
            icon: Bot,
            load: () => import("./provider-settings.svelte"),
        });
        add("activity", { id: agentActivityID, title: "agent.title", order: 80, secondaryView: agentViewID }, { icon: Bot });
        add("view", { id: agentViewID, title: "agent.title", kind: "custom", region: "secondary", order: -100, fill: true, hideContainerClose: true, actions: [
            { id: agentHistoryID, action: { id: agentHistoryID }, placement: "header", order: 10 },
            { id: agentSettingsID, action: { id: agentSettingsID }, placement: "header", order: 20 },
            { id: agentNewChatID, action: { id: agentNewChatID }, placement: "create", title: "agent.new" },
        ] }, {
            icon: Bot,
            load: () => import("./assistant.svelte"),
        });
        add("action", { id: agentOpenID, title: "agent.open" }, {
            icon: Bot,
            available: ({ layer }) => layer !== "modal",
            run: open,
        });
        add("action", { id: agentHistoryID, title: "agent.chatHistory", listed: false }, {
            icon: History,
            available: ({ layer }) => layer !== "modal",
            run: () => historyVisible.update(value => !value),
        });
        add("action", { id: agentSettingsID, title: "agent.settings" }, {
            icon: Settings,
            available: ({ layer }) => layer !== "modal",
            run: openSettings,
        });
    });
}

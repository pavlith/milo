import { Bot } from "@lucide/svelte";
import { createContext } from "svelte";
import type { ContributionRegistry } from "@milo-platform/workbench/contributions";

export const agentViewID = "milo.agent.view";
export const agentActivityID = "milo.agent.activity";
export const agentOpenID = "milo.agent.open";
export const agentSettingsID = "milo.agent.settings";
export const agentSettingsPageID = "milo.agent.providers";
export const [useAgentRegistry, provideAgentRegistry] = createContext<ContributionRegistry>();

export function registerAgent(registry: ContributionRegistry, open: () => void, openSettings: () => void) {
    return registry.activate("milo.agent", (add) => {
        add("settingsPage", { id: agentSettingsPageID, title: "agent.title", pluginName: "agent.title", description: "agent.providerDescription" }, {
            icon: Bot,
            load: () => import("./provider-settings.svelte"),
        });
        add("activity", { id: agentActivityID, title: "agent.title", order: 80 }, { icon: Bot });
        add("view", { id: "milo.agent.history", title: "agent.chatHistory", kind: "custom", region: "primary", activity: agentActivityID, movable: false }, {
            icon: Bot,
            load: () => import("./sidebar.svelte"),
        });
        add("view", { id: agentViewID, title: "agent.title", kind: "custom", region: "secondary", order: -100 }, {
            icon: Bot,
            load: () => import("./assistant.svelte"),
        });
        add("action", { id: agentOpenID, title: "agent.open" }, {
            icon: Bot,
            available: ({ layer }) => layer !== "modal",
            run: open,
        });
        add("action", { id: agentSettingsID, title: "agent.settings" }, {
            icon: Bot,
            available: ({ layer }) => layer !== "modal",
            run: openSettings,
        });
        add("headerAction", { id: "milo.agent.header", title: "agent.open", action: { id: agentOpenID }, order: 20 }, { icon: Bot });
    });
}

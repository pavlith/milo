import { Bot } from "@lucide/svelte";
import { createContext } from "svelte";
import type { ContributionRegistry } from "@milo-platform/workbench/contributions";

export const agentViewID = "milo.agent.view";
const openID = "milo.agent.open";
export const [useAgentRegistry, provideAgentRegistry] = createContext<ContributionRegistry>();

export function registerAgent(registry: ContributionRegistry, open: () => void) {
    return registry.activate("milo.agent", (add) => {
        add("settingsPage", { id: "milo.agent.providers", title: "agent.providers", pluginName: "agent.title", description: "agent.providerDescription" }, {
            icon: Bot,
            load: () => import("./provider-settings.svelte"),
        });
        add("view", { id: agentViewID, title: "agent.title", kind: "custom", region: "secondary", order: -100 }, {
            icon: Bot,
            load: () => import("./assistant.svelte"),
        });
        add("action", { id: openID, title: "agent.open" }, {
            icon: Bot,
            available: ({ layer }) => layer !== "modal",
            run: open,
        });
        add("headerAction", { id: "milo.agent.header", title: "agent.open", action: { id: openID }, order: 20 }, { icon: Bot });
    });
}

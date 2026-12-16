import { Network } from "@lucide/svelte";
import type { ContributionRegistry } from "@milo-platform/workbench/contributions";

export const knowledgeViewID = "milo.knowledge.view";
const openID = "milo.knowledge.open";

export function registerKnowledge(registry: ContributionRegistry, open: () => void) {
    return registry.activate("milo.knowledge", (add) => {
        add("view", { id: knowledgeViewID, title: "knowledge.title", kind: "custom", region: "secondary", order: -90 }, {
            icon: Network,
            load: () => import("./inspector.svelte"),
        });
        add("action", { id: openID, title: "knowledge.open" }, {
            icon: Network,
            available: ({ layer }) => layer !== "modal",
            run: open,
        });
        add("headerAction", { id: "milo.knowledge.header", title: "knowledge.open", action: { id: openID }, order: 30 }, { icon: Network });
    });
}

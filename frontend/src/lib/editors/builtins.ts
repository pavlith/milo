import type { ContributionRegistry } from "$lib/contributions";
import { welcomeEditor, workbenchOwner } from "$lib/modules/action/ids";
import { LayoutTemplate } from "@lucide/svelte";

export function registerWelcome(registry: ContributionRegistry) {
    registry.register(
        workbenchOwner,
        "editor",
        { id: welcomeEditor, title: "tab.welcome", kind: "singleton", restore: true, preview: false },
        { icon: LayoutTemplate, load: () => import("$lib/components/pane/welcome.svelte") }
    );
}

import type { ContributionRegistry } from "@milo-platform/workbench/contributions";
import { welcomeEditor, workbenchOwner } from "@milo-platform/workbench/actions/ids";
import { LayoutTemplate } from "@lucide/svelte";

export function registerWelcome(registry: ContributionRegistry) {
    registry.register(
        workbenchOwner,
        "editor",
        { id: welcomeEditor, title: "tab.welcome", kind: "singleton", restore: true, preview: false },
        { icon: LayoutTemplate, load: () => import("$lib/components/pane/welcome.svelte") }
    );
}

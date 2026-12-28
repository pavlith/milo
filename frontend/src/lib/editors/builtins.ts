import type { ContributionRegistry } from "@pavlith/ide/runtime/contributions";
import { welcomeEditor, workbenchOwner } from "@pavlith/ide/runtime/actions/ids";
import { LayoutTemplate } from "@lucide/svelte";

export function registerWelcome(registry: ContributionRegistry) {
    registry.register(
        workbenchOwner,
        "editor",
        { id: welcomeEditor, title: "tab.welcome", kind: "singleton", restore: true, preview: false },
        { icon: LayoutTemplate, load: () => import("$lib/components/pane/welcome.svelte") }
    );
}

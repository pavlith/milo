import { SampleSession, type SampleResource } from "$lib/components/pane/demo/sample-session";
import type { ContributionRegistry } from "$lib/contributions";
import { workbenchOwner } from "$lib/modules/action/ids";
import { FileText, LayoutTemplate } from "@lucide/svelte";

export const legacyEditorChoices = ["welcome", "sample", "sample-alternate"].map((id) => ({
    id: workbenchOwner + "." + id,
    legacyId: id,
}));

export function registerBuiltinEditors(registry: ContributionRegistry) {
    const resources = new Map<string, SampleResource>([
        ["sample-a", { title: "tab.sample", text: "This is the first sample.\n" }],
        ["sample-b", { title: "tab.sampleAlternate", text: "This is the second sample.\n" }],
    ]);
    return registry.activate(workbenchOwner, (add) => {
        add(
            "editor",
            {
                id: workbenchOwner + ".welcome",
                title: "tab.welcome",
                kind: "singleton",
                restore: true,
                preview: false,
            },
            {
                icon: LayoutTemplate,
                load: () => import("$lib/components/pane/demo/welcome.svelte"),
            }
        );
        add(
            "editor",
            {
                id: workbenchOwner + ".sample",
                title: "tab.sample",
                kind: "resource",
                choices: Array.from(resources, ([resource, { title }], index) => ({
                    id: legacyEditorChoices[index + 1].id,
                    resource,
                    title,
                    preview: true,
                })),
            },
            {
                icon: FileText,
                describe: (resource) => resources.get(resource),
                canRestore: (resource) => resources.has(resource),
                createSession: ({ resource }, onChange) => {
                    const sample = resources.get(resource ?? "");
                    if (!sample) throw new Error("Sample is unavailable");
                    return new SampleSession(sample, onChange);
                },
                load: () => import("$lib/components/pane/demo/sample.svelte"),
            }
        );
    });
}

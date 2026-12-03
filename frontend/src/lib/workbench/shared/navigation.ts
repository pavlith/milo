import type { RegisterContribution } from "../../contributions.ts";
import type { EditorManager } from "../../editors/manager.ts";
import type { EditorWorkspace } from "../../editors/model.ts";
import { actionIDs } from "../../modules/action/ids.ts";
import type { Arguments } from "../../modules/action/registry.ts";

export function createEditorNavigation(
    manager: EditorManager,
    workspace: () => EditorWorkspace = () => manager.state,
    focus: () => void | Promise<void> = () => {}
) {
    const choice = (id: string) => manager.registry.listChoices().find((item) => item.id === id);
    const group = (args: Arguments) =>
        workspace().groups.find(({ id }) => id === (args.group ?? workspace().focusedGroupId));
    const tab = (id: string) => workspace().groups.flatMap(({ tabs }) => tabs).find((item) => item.id === id);

    async function openChoice(id: string, args: Arguments = {}) {
        const input = choice(id);
        if (!input || !group(args)) return;
        const opened = manager.open(input, {
            groupId: args.group,
            preview: args.preview === "true" && input.preview,
        });
        if (opened && args.preview !== "true") await focus();
        return opened;
    }

    function register(add: RegisterContribution) {
        const available = ({ layer }: { layer: string }) => layer !== "modal";
        add("action",
            { id: actionIDs.openEditor, title: "workbench.tab.open", category: "workbench.editor", listed: false },
            {
                available,
                validate: (args) => typeof args.choice === "string" &&
                    Object.keys(args).every((key) => ["choice", "group", "preview"].includes(key)) &&
                    !!group(args) && (args.preview === undefined || args.preview === "true"),
                enabled: (_context, { choice: id }) => {
                    const input = choice(id);
                    return !!input && !!manager.registry.resolve(input);
                },
                run: (args) => openChoice(args.choice, args),
            }
        );
        add("action",
            { id: actionIDs.focusTab, title: "workbench.tab.open", category: "workbench.editor", listed: false },
            {
                available,
                validate: (args) => Object.keys(args).length === 1 && typeof args.tab === "string",
                enabled: (_context, args) => !!tab(args.tab),
                run: async (args) => {
                    if (!tab(args.tab)) return;
                    manager.focusTab(args.tab);
                    await focus();
                },
            }
        );
    }

    return { choice, openChoice, register };
}

import { focusActiveEditor } from "./components/editor-area/focus.ts";
import type { RegisterContribution } from "./contributions.ts";
import type { EditorManager } from "./editors/manager";
import { activeTab, type EditorGroup, type EditorWorkspace } from "./editors/model.ts";
import { actionIDs, welcomeEditor } from "./modules/action/ids.ts";
import type { Action, ActionIcon, Arguments } from "./modules/action/registry";

export function registerEditorActions(
    add: RegisterContribution,
    manager: EditorManager,
    workspace: () => EditorWorkspace,
    icons: Partial<Record<string, ActionIcon>> = {}
) {
    const findGroup = (args: Arguments) =>
        workspace().groups.find(({ id }) => id === (args.group ?? workspace().focusedGroupId));
    const groupArgs = (args: Arguments) => Object.keys(args).every((key) => key === "group") && !!findGroup(args);
    const findTab = (id: string) =>
        workspace()
            .groups.flatMap(({ tabs }) => tabs)
            .find((tab) => tab.id === id);
    const tabArgs = (args: Arguments) =>
        Object.keys(args).length === 0 || (Object.keys(args).length === 1 && typeof args.tab === "string");
    const split = () => workspace().groups.length > 1;
    type EditorAction = Omit<Action, "owner" | "run"> & { run: Action["run"]; focus?: boolean };
    const register = ({ focus = true, run, title, icon, enabled, validate, available, ...action }: EditorAction) =>
        add(
            "action",
            {
                category: "workbench.editor",
                title: typeof title === "string" ? title : "workbench.tab.open",
                ...action,
            },
            {
                formatTitle: typeof title === "function" ? title : undefined,
                available: available ?? (({ layer }) => layer !== "modal"),
                icon: icon ?? icons[action.id],
                enabled,
                validate,
                run: async (args, signal, context, owner) => {
                    const previous = activeTab(manager.focusedGroup)?.id;
                    const previousGroup = manager.focusedGroup.id;
                    const forceFocus = await run(args, signal, context, owner);
                    if (
                        focus &&
                        (forceFocus === true ||
                            previous !== activeTab(manager.focusedGroup)?.id ||
                            previousGroup !== manager.focusedGroup.id)
                    ) {
                        await focusActiveEditor(manager);
                    }
                },
            }
        );

    const targeted =
        (run: (group: EditorGroup) => unknown): Action["run"] =>
        (args) => {
            const target = findGroup(args);
            if (!target) return;
            return run(target);
        };
    const getChoice = (id: string) => manager.registry.listChoices().find((choice) => choice.id === id);
    const open = async (id: string, args: Arguments) => {
        const choice = getChoice(id);
        if (!choice) return;
        const opened = manager.open(choice, {
            groupId: args.group,
            preview: args.preview === "true" && choice.preview,
        });
        if (opened && args.preview !== "true") await focusActiveEditor(manager);
    };
    const openArgs = (args: Arguments, allowed: readonly string[]) =>
        Object.keys(args).every((key) => allowed.includes(key)) &&
        !!findGroup(args) &&
        (args.preview === undefined || args.preview === "true");
    register({
        id: actionIDs.openWelcome,
        title: (t) => t("workbench.command.open", t("tab.welcome")),
        icon: getChoice(welcomeEditor)?.icon,
        focus: false,
        run: () => open(welcomeEditor, {}),
    });
    const commands: EditorAction[] = [
        {
            id: actionIDs.openEditor,
            title: "workbench.tab.open",
            listed: false,
            focus: false,
            validate: (args) => typeof args.choice === "string" && openArgs(args, ["choice", "group", "preview"]),
            enabled: (_context, { choice }) => {
                const input = getChoice(choice);
                return !!input && !!manager.registry.resolve(input);
            },
            run: (args) => open(args.choice, args),
        },
        {
            id: actionIDs.split,
            title: "workbench.editor.split",
            binding: { key: "\\", code: "Backslash", context: "group", editable: true },
            requires: ["group"],
            validate: groupArgs,
            enabled: (_context, args) => findGroup(args) === workspace().groups[0],
            run: targeted((group) => {
                manager.focusGroup(group.id);
                manager.splitRight();
            }),
        },
        {
            id: actionIDs.focusOther,
            title: "workbench.editor.focusOther",
            requires: ["multiple-groups"],
            validate: groupArgs,
            run: targeted((group) => {
                manager.focusGroup(group.id);
                manager.focusOtherGroup();
            }),
        },
        {
            id: actionIDs.moveGroup,
            title: "workbench.editor.moveGroup",
            requires: ["editor"],
            validate: tabArgs,
            enabled: (_context, { tab }) => !tab || !!findTab(tab),
            run: ({ tab }) => {
                const id = tab ?? manager.focusedGroup.activeId;
                if (id) manager.moveToOtherGroup(id);
            },
        },
        ...(
            [
                [actionIDs.nextTab, "workbench.editor.next", false, 1],
                [actionIDs.previousTab, "workbench.editor.previous", true, -1],
            ] as const
        ).map(([id, title, shift, direction]): EditorAction => ({
            id,
            title,
            requires: ["group"],
            binding: { key: "tab", code: "Tab", shift, context: "group", editable: true },
            enabled: () => (findGroup({})?.tabs.length ?? 0) > 1,
            run: () => manager.navigate(direction),
        })),
        {
            id: actionIDs.closeTab,
            title: "workbench.command.close",
            binding: { key: "w", context: "group", editable: true },
            requires: ["group"],
            validate: tabArgs,
            enabled: (_context, { tab }) =>
                tab ? !!findTab(tab) : !!activeTab(manager.focusedGroup) || split(),
            run: async ({ tab }) => {
                const target = tab ? findTab(tab) : activeTab(manager.focusedGroup);
                if (target) await manager.close(target.groupId, "self", target.id);
                else if (!tab && split()) await manager.closeGroup(manager.focusedGroup.id);
            },
        },
        {
            id: actionIDs.reopenTab,
            title: "workbench.editor.reopen",
            binding: { key: "t", shift: true, context: "group", editable: true },
            requires: ["group"],
            enabled: () => {
                workspace();
                return manager.canReopen;
            },
            run: () => {
                manager.reopen();
            },
        },
        {
            id: actionIDs.closeGroup,
            title: "workbench.editor.closeGroup",
            requires: ["multiple-groups"],
            validate: groupArgs,
            enabled: split,
            run: targeted((group) => manager.closeGroup(group.id)),
        },
        {
            id: actionIDs.mergeGroups,
            title: "workbench.editor.mergeGroups",
            requires: ["multiple-groups"],
            validate: groupArgs,
            enabled: split,
            run: targeted((group) => manager.mergeGroups(group.id)),
        },
        {
            id: actionIDs.maximizeGroup,
            title: (t) => t(workspace().maximizedGroupId ? "workbench.editor.restoreGroup" : "workbench.editor.maximizeGroup"),
            requires: ["multiple-groups"],
            validate: groupArgs,
            enabled: split,
            run: targeted((group) => manager.toggleMaximizeGroup(group.id)),
        },
        {
            id: actionIDs.focusTab,
            title: "workbench.tab.open",
            listed: false,
            validate: (args) => Object.keys(args).length === 1 && typeof args.tab === "string",
            enabled: (_context, { tab }) => workspace().groups.some(({ tabs }) => tabs.some(({ id }) => id === tab)),
            run: ({ tab }) => {
                manager.focusTab(tab);
                return true;
            },
        },
    ];
    commands.forEach(register);
}

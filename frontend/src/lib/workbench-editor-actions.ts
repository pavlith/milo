import { focusActiveEditor } from "@pavlith/ide/desktop/components/editor-area/focus";
import type { RegisterContribution } from "@milo-platform/workbench/contributions";
import type { EditorManager } from "@milo-platform/workbench/editors/manager";
import { activeTab, type EditorGroup, type EditorWorkspace } from "@milo-platform/workbench/editors/model";
import { actionIDs, welcomeEditor } from "@milo-platform/workbench/actions/ids";
import type { Action, ActionIcon, Arguments } from "@milo-platform/workbench/actions/registry";
import { createEditorNavigation } from "@milo-platform/workbench/shared/navigation";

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
    const navigation = createEditorNavigation(manager, workspace, () => focusActiveEditor(manager));
    navigation.register(add);
    register({
        id: actionIDs.openWelcome,
        title: (t) => t("workbench.command.open", t("tab.welcome")),
        icon: navigation.choice(welcomeEditor)?.icon,
        focus: false,
        run: () => navigation.openChoice(welcomeEditor),
    });
    const commands: EditorAction[] = [
        {
            id: actionIDs.split,
            title: "workbench.editor.split",
            binding: { key: "\\", code: "Backslash", context: "group", editable: true },
            requires: ["group"],
            validate: groupArgs,
            enabled: (_context, args) => !!findGroup(args) && workspace().groups.length < 32,
            run: targeted((group) => {
                manager.focusGroup(group.id);
                manager.split("horizontal");
            }),
        },
        {
            id: actionIDs.splitDown,
            title: "workbench.editor.splitDown",
            requires: ["group"],
            validate: groupArgs,
            enabled: (_context, args) => !!findGroup(args) && workspace().groups.length < 32,
            run: targeted((group) => {
                manager.focusGroup(group.id);
                manager.split("vertical");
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
    ];
    commands.forEach(register);
}

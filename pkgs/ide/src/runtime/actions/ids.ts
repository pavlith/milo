export const workbenchOwner = "milo.workbench";
export const welcomeEditor = workbenchOwner + ".welcome";

export const actionIDs = {
    commands: workbenchOwner + ".commands",
    search: workbenchOwner + ".search",
    shortcuts: workbenchOwner + ".keyboard-shortcuts",
    quit: workbenchOwner + ".quit",
    settings: "milo.settings.open",
    output: "milo.logger.open",
    tasks: "milo.task.open",
    notifications: "milo.notify.open",
    clearOutput: "logger.clear",
    openWelcome: workbenchOwner + ".open-welcome",
    openEditor: workbenchOwner + ".open-editor",
    focusTab: workbenchOwner + ".focus-tab",
    splitDown: workbenchOwner + ".split-editor-down",
    split: workbenchOwner + ".split-editor",
    focusOther: workbenchOwner + ".focus-other-group",
    focusFirstGroup: workbenchOwner + ".focus-first-group",
    focusSecondGroup: workbenchOwner + ".focus-second-group",
    focusNextRegion: workbenchOwner + ".focus-next-region",
    focusPreviousRegion: workbenchOwner + ".focus-previous-region",
    moveGroup: workbenchOwner + ".move-editor-group",
    nextTab: workbenchOwner + ".next-tab",
    previousTab: workbenchOwner + ".previous-tab",
    closeTab: workbenchOwner + ".close-active-tab",
    reopenTab: workbenchOwner + ".reopen-tab",
    closeGroup: workbenchOwner + ".close-editor-group",
    mergeGroups: workbenchOwner + ".merge-editor-groups",
    resetLayout: workbenchOwner + ".reset-layout",
    maximizePanel: workbenchOwner + ".toggle-maximize-panel",
    focusMode: workbenchOwner + ".focus-mode",
    maximizeGroup: workbenchOwner + ".toggle-maximize-editor-group",
} as const;

export const paneAction = (region: string) => workbenchOwner + ".toggle-" + region;

export const editorMenuActions = [
    actionIDs.split,
    actionIDs.splitDown,
    actionIDs.focusOther,
    actionIDs.moveGroup,
    actionIDs.nextTab,
    actionIDs.previousTab,
    actionIDs.closeTab,
    actionIDs.reopenTab,
    actionIDs.closeGroup,
    actionIDs.mergeGroups,
    actionIDs.maximizeGroup,
];

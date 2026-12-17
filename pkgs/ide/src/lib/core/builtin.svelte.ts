import { SvelteSet } from 'svelte/reactivity';
import type { WorkbenchState } from '../workbench/state.svelte';
import { constants } from '../commands/constants';

function factories(bench: WorkbenchState) {
    const named = (id: string) => ({ id, title: bench.prefs.t(id) });
    return {
        builtInExplorerActivityItem: () => named(constants.EXPLORER_ACTIVITY_ITEM),
        builtInSearchActivityItem: () => named(constants.SEARCH_ACTIVITY_ITEM),
        builtInExplorerFolderPanel: () => named(constants.SAMPLE_FOLDER_PANEL_ID),
        builtInExplorerEditorPanel: () => named(constants.EDITOR_PANEL_ID),
        builtInExplorerOutlinePanel: () => named(constants.OUTLINE_PANEL_ID),
        builtInPanelProblems: () => named(constants.PANEL_PROBLEMS),
        builtInOutputPanel: () => named(constants.PANEL_OUTPUT),
        builtInNotification: () => named('notification.title'),
        builtInStatusProblems: () => named(constants.STATUS_PROBLEMS),
        builtInMenuBarData: () => bench.commands.menus,
        BuiltInEditorOptions: () => bench.editorOptions,
        builtInEditorInitialActions: () => bench.defaultActions,
        builtInEditorInitialMenu: () => bench.defaultMenus,
        BuiltInSettingsTab: () => bench.settingsFile,
        builtInSearchAddons: () => bench.search.options,
        builtInReplaceAddons: () => ({ preserveCase: bench.search.preserve }),
        builtInExplorerHeaderToolbar: () => [...bench.explorer.actions.values()],
        activityBarData: () => bench.activity.items,
    };
}
export type BuiltinName = keyof ReturnType<typeof factories>;
export class Builtin {
    private disabled = new SvelteSet<BuiltinName>();
    private modules: ReturnType<typeof factories>;
    constructor(private bench: WorkbenchState) {
        this.modules = factories(bench);
    }
    enabled(id: BuiltinName) {
        return !this.disabled.has(id);
    }
    inactiveModule(id: BuiltinName) {
        if (!Object.hasOwn(this.modules, id) || !this.enabled(id)) return false;
        this.disabled.add(id);
        return true;
    }
    getModule(id: BuiltinName) {
        const module = this.modules[id];
        if (!module) return;
        const active = this.enabled(id);
        return { id, module, active, value: active ? module() : undefined };
    }
    getModules() {
        const names = Object.keys(this.modules) as BuiltinName[];
        return Object.fromEntries(
            names.filter((id) => this.enabled(id)).map((id) => [id, this.modules[id]()])
        );
    }
    getConstants() {
        return this.bench.commands.getConstants();
    }
    getConstant(id: keyof typeof constants) {
        return this.bench.commands.getConstant(id);
    }
    inactiveConstant(id: keyof typeof constants) {
        return this.bench.commands.inactiveConstant(id);
    }
    reset() {
        this.disabled.clear();
        this.bench.commands.reset();
    }
}

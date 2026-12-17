import { Controller } from './base';
import type { Command, Problem } from '../extensions/contributions.svelte';
import type { PaneSize } from '../workbench/layout.svelte';
import type { Settings } from '../settings/preferences.svelte';
import { constants as ids } from '../commands/constants';
export class ActivityBarController extends Controller {
    onClick = (id: string) => this.bench.activity.toggleBar(id);
    onChange = (id?: string) => this.bench.activity.setActive(id);
    onContextMenuClick = (id: string) => this.bench.activity.toggleContextMenuChecked(id);
}
export class AuxiliaryController extends Controller {
    onClick = (id: string | null) => (this.bench.auxiliary = id);
}
export class LayoutController extends Controller {
    onWorkbenchDidMount = (container: HTMLElement) => this.bench.events.emit('ready', container);
    onPaneSizeChange = (sizes: PaneSize[]) => this.bench.layout.setPaneSize(sizes);
    onHorizontalPaneSizeChange = (sizes: PaneSize[]) => this.bench.layout.setHorizontalPaneSize(sizes);
}
export class MenuBarController extends Controller {
    getMenuBarData = () => this.bench.commands.menus;
    onSelect = (item: Command) => this.bench.commands.run(item);
    onClick = (id: string, ...args: unknown[]) => this.bench.commands.executeCommand(id, ...args);
}
export class NotificationController extends Controller {
    onCloseNotification = (id: string | number) => this.bench.notifications.remove(id);
    onClick = () => this.bench.notifications.toggleNotification();
    onActionBarClick = (id: string) => {
        if (id === ids.NOTIFICATION_CLEAR_ALL_ID) this.bench.notifications.clear();
        if (id === ids.NOTIFICATION_HIDE_ID && this.bench.panelTab === 'Notifications')
            this.bench.panel = false;
    };
}
export class PanelController extends Controller {
    onTabChange = (id: string) => this.bench.showPanel(id);
    onClose = () => this.bench.molecule.panel.close();
    onToolbarClick = (id: string) => {
        if (id === ids.PANEL_TOOLBOX_CLOSE) return this.onClose();
        if (id === ids.PANEL_TOOLBOX_RESIZE || id === ids.PANEL_TOOLBOX_RESTORE_SIZE)
            return this.bench.molecule.panel.toggleMaximize();
        this.bench.events.emit('panelTool', id);
        if (id === 'clear') {
            if (this.bench.panelTab === 'Output') this.bench.output = [];
            if (this.bench.panelTab === 'Notifications') this.bench.notifications.clear();
        }
    };
}
export class ProblemsController extends Controller {
    onClick = () => this.bench.molecule.problems.toggleProblems();
    onSelect = (issue: Problem) => this.bench.molecule.problems.select(issue);
}
export class SettingsController extends Controller {
    open = () => this.bench.openSettings();
    update = (settings: Partial<Settings>) => this.bench.prefs.update(settings);
}
export class SidebarController extends Controller {
    setActive = (id: string | null) => (this.bench.view = id);
}
export class StatusBarController extends Controller {
    onClick = (id: string) => this.bench.events.emit('status', id);
    onContextMenuClick = (id: string) => {
        if (id === ids.STATUS_BAR_HIDE_ID) this.bench.layout.setStatusBar(true);
    };
}

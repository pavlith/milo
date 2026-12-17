import type { WorkbenchState } from './state.svelte';
import type { View } from '../extensions/contributions.svelte';
import { constants as ids } from '../commands/constants';
export function createViewServices(bench: WorkbenchState) {
    const listen = bench.events.listen;
    function closePanel() {
        bench.panel = false;
        bench.events.emit('panelClose', bench.panelTab);
    }
    function togglePanelMaximize() {
        bench.events.emit('panelTool', bench.maximized ? 'restore' : 'maximize');
        bench.maximized = !bench.maximized;
    }
    function viewService(area: View['area']) {
        return {
            add(view: Omit<View, 'area'>, option?: boolean | 'left' | 'right') {
                if (typeof option === 'string') view = { ...view, align: option };

                const id = 'view:' + area + ':' + view.id;
                bench.extensions.load({ id, views: [{ ...view, area }] }, bench);
                if (option === true) {
                    if (area === 'sidebar') bench.view = view.id;
                    if (area === 'auxiliary') bench.auxiliary = view.id;
                    if (area === 'panel') bench.showPanel(view.id);
                }
                return { dispose: () => bench.extensions.unload(id) };
            },
            remove(id: string) {
                bench.extensions.unload('view:' + area + ':' + id);
            },
            reset() {
                for (const view of bench.extensions.area(area))
                    bench.extensions.unload('view:' + area + ':' + view.id);
            },
            get(id: string) {
                return bench.extensions.area(area).find((view) => view.id === id);
            },
            getAll() {
                return bench.extensions.area(area);
            },
            update(view: Omit<View, 'area'>) {
                if (bench.extensions.views.get(view.id)?.area === area)
                    bench.extensions.views.set(view.id, { ...view, area });
            },
        };
    }
    return {
        activityBar: bench.activity,
        sidebar: { ...viewService('sidebar'), setActive: (id?: string) => (bench.view = id ?? null) },
        auxiliaryBar: {
            ...viewService('auxiliary'),
            setActive: (id?: string) => (bench.auxiliary = id ?? null),
            getCurrentTab: () =>
                bench.extensions.area('auxiliary').find((view) => view.id === bench.auxiliary),
            onTabClick: listen('auxiliary'),
            addAuxiliaryBar(items: Omit<View, 'area'> | Omit<View, 'area'>[]) {
                for (const item of Array.isArray(items) ? items : [items])
                    viewService('auxiliary').add(item);
            },
        },
        statusBar: {
            ...viewService('status'),
            getStatusBarItem: viewService('status').get,
            onClick: listen('status'),
        },
        panel: {
            ...viewService('panel'),
            getOutputValue: () => bench.output.join('\n'),
            cleanOutput: () => (bench.output = []),
            onTabChange: listen('panel'),
            onTabClose: listen('panelClose'),
            onToolbarClick: listen('panelTool'),
            runToolbarAction(id: string) {
                if (id === ids.PANEL_TOOLBOX_CLOSE) return closePanel();
                if (id === ids.PANEL_TOOLBOX_RESIZE || id === ids.PANEL_TOOLBOX_RESTORE_SIZE)
                    return togglePanelMaximize();
                bench.events.emit('panelTool', id);
                if (id === 'clear') {
                    if (bench.panelTab === 'Output') bench.output = [];
                    if (bench.panelTab === 'Notifications') bench.notifications.clear();
                }
            },
            close: closePanel,
            toggleMaximize: togglePanelMaximize,
            setActive: (id: string) => bench.showPanel(id),
            appendOutput: (text: string) => bench.output.push(text),
            getPanel: (id: string) => bench.extensions.area('panel').find((item) => item.id === id),
            open(item: Omit<View, 'area'>) {
                if (!bench.extensions.views.has(item.id)) viewService('panel').add(item);
                bench.showPanel(item.id);
            },
            reset() {
                bench.panel = false;
                bench.maximized = false;
                bench.panelTab = 'Output';
                bench.output = [];
            },
        },
    };
}

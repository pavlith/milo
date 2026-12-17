import type { PaneGroup } from 'paneforge';
import type { WorkbenchState } from './state.svelte';

export type PaneSize = number | string;
export type Direction = 'horizontal' | 'vertical';

export function resolvePaneSizes(sizes: PaneSize[], extent: number): number[] {
    if (!sizes.length) return [];
    const values = sizes.map((size) => {
        if (size === 'auto') return null;
        if (typeof size === 'string' && !/^\d+(?:\.\d+)?(?:%|px)?$/.test(size))
            throw Error('Invalid pane size');
        const n = Number.parseFloat(String(size));
        if (!Number.isFinite(n) || n < 0) throw Error('Invalid pane size');
        if (typeof size === 'string' && size.endsWith('%')) return n;
        if (!Number.isFinite(extent) || extent <= 0) throw Error('Pane container has no extent');
        return (100 * n) / extent;
    });
    const used = values.reduce<number>((sum, value) => sum + (value ?? 0), 0);
    const remaining = values.filter((v) => v === null).length;
    const result = values.map((value) => value ?? Math.max(0, 100 - used) / remaining);
    const total = result.reduce((a, b) => a + b, 0);
    if (!total) throw Error('Pane sizes must have a positive total');
    return result.map((v) => (100 * v) / total);
}
function resize(group: PaneGroup | undefined, sizes: PaneSize[], extent: number) {
    if (!group || group.getLayout().length !== sizes.length) return;
    group.setLayout(resolvePaneSizes(sizes, extent));
}

export class Layout {
    outer?: PaneGroup;
    inner?: PaneGroup;
    groups?: PaneGroup;
    outerElement?: HTMLElement | null;
    innerElement?: HTMLElement | null;
    groupsElement?: HTMLElement | null;
    position = $state<'left' | 'right'>('left');
    constructor(private bench: WorkbenchState) {}
    get container() {
        return this.bench.container ?? null;
    }
    onWorkbenchDidMount = (fn: (element: HTMLElement) => void) => this.bench.events.on('ready', fn);
    getState() {
        const percentages = (group?: PaneGroup) => group?.getLayout().map((size) => size + '%') ?? [];
        return {
            splitPanePos: percentages(this.outer),
            horizontalSplitPanePos: percentages(this.inner),
            groupSplitPos: percentages(this.groups),
            activityBar: { hidden: !this.bench.prefs.activity },
            auxiliaryBar: { hidden: !this.bench.auxiliary },
            panel: { hidden: !this.bench.panel, panelMaximized: this.bench.maximized },
            statusBar: { hidden: !this.bench.prefs.status },
            sidebar: { hidden: !this.bench.view, position: this.position },
            menuBar: { hidden: !this.bench.prefs.menu, mode: this.getMenuBarMode() },
            editorGroupDirection: this.bench.direction,
        };
    }
    setPaneSize(sizes: PaneSize[]) {
        resize(this.outer, sizes, this.outerElement?.clientWidth ?? 0);
    }
    setHorizontalPaneSize(sizes: PaneSize[]) {
        resize(this.inner, sizes, this.innerElement?.clientHeight ?? 0);
    }
    setGroupSplitSize(sizes: PaneSize[]) {
        const extent =
            this.bench.direction === 'horizontal'
                ? this.groupsElement?.clientWidth
                : this.groupsElement?.clientHeight;
        resize(this.groups, sizes, extent ?? 0);
    }
    setSideBarPosition(position: 'left' | 'right') {
        this.position = position;
    }
    setEditorGroupDirection(value: Direction | ((old: Direction) => Direction)) {
        const next = typeof value === 'function' ? value(this.bench.direction) : value;
        if (next === this.bench.direction) return;
        this.bench.direction = next;
        this.bench.events.emit('layout', next);
    }
    setMenuBarMode(mode: Direction) {
        this.bench.prefs.verticalMenu = mode === 'vertical';
    }
    getMenuBarMode() {
        return this.bench.prefs.verticalMenu ? 'vertical' : 'horizontal';
    }
    setSideBar(hidden: boolean) {
        this.bench.view = hidden ? null : (this.bench.view ?? 'Explorer');
        return hidden;
    }
    setPanel(hidden: boolean) {
        this.bench.panel = !hidden;
        return hidden;
    }
    setActivityBar(hidden: boolean) {
        this.bench.prefs.activity = !hidden;
        return hidden;
    }
    setStatusBar(hidden: boolean) {
        this.bench.prefs.status = !hidden;
        return hidden;
    }
    setAuxiliaryBar(hidden: boolean | ((previous: boolean) => boolean)) {
        const next = typeof hidden === 'function' ? hidden(!this.bench.auxiliary) : hidden;
        this.bench.auxiliary = next ? null : (this.bench.auxiliary ?? 'Settings');
        return next;
    }
    toggleMenuBarVisibility = () => !(this.bench.prefs.menu = !this.bench.prefs.menu);
    toggleActivityBarVisibility = () => this.setActivityBar(this.bench.prefs.activity);
    toggleStatusBarVisibility = () => this.setStatusBar(this.bench.prefs.status);
    toggleSidebarVisibility = () => this.setSideBar(!!this.bench.view);
    togglePanelVisibility = () => this.setPanel(this.bench.panel);
    togglePanelMaximized = () => (this.bench.maximized = !this.bench.maximized);
    reset = () => {
        this.bench.view = 'Explorer';
        this.bench.auxiliary = null;
        this.position = 'left';
        this.setEditorGroupDirection('horizontal');
        this.bench.panel = false;
        this.bench.maximized = false;
        this.bench.prefs.update({ menu: true, verticalMenu: false, activity: true, status: true });
        this.setPaneSize(['22%', '78%']);
        this.setGroupSplitSize(this.bench.groups.map(() => 1));
    };
}

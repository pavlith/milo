import { serializeEditorWorkspace } from '../../runtime/editors/persistence';
import { tick } from 'svelte';
import {
    LayoutPersistence,
    parseWorkbenchLayout,
    type WorkbenchLayoutSnapshot,
    type LayoutStorage,
} from '../layout/persistence';
import type { PaneGroup } from 'paneforge';
import type { WorkbenchState } from './state.svelte';
import { projectWorkbenchLayout } from '../layout/projection';
import { findLayoutNode } from '../layout/model';
import { LayoutRuntime } from '../layout/runtime.svelte';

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
    get mode() {
        return this.runtime.mode;
    }
    set mode(value: import('../layout/runtime.svelte').LayoutMode) {
        this.runtime.mode = value;
    }
    toggleFocusMode = () => {
        this.mode = this.mode === 'focus' ? 'normal' : 'focus';
        this.focusEditor();
    };
    toggleZenMode = () => {
        this.mode = this.mode === 'zen' ? 'normal' : 'zen';
        this.focusEditor();
    };
    private focusEditor() {
        void tick().then(() => {
            const editor = this.bench.editors?.instances.get(this.bench.current);
            if (editor) editor.focus();
            else this.bench.container?.focus({ preventScroll: true });
        });
    }
    applyPreset = (preset: import('../layout/runtime.svelte').LayoutPreset) => {
        if (preset === 'custom') {
            this.runtime.applyPreset(preset);
            return;
        }
        this.mode = 'normal';
        this.runtime.applyPreset(preset);
        this.primaryView = preset === 'minimal' ? null : 'Explorer';
        this.secondaryView = preset === 'data' ? 'Settings' : null;
        this.panelVisible = preset === 'data';
        this.scheduleSave();
        this.focusEditor();
    };
    outer?: PaneGroup;
    inner?: PaneGroup;
    groups?: PaneGroup;
    outerElement?: HTMLElement | null;
    innerElement?: HTMLElement | null;
    groupsElement?: HTMLElement | null;
    private readonly runtime = new LayoutRuntime();
    private persistence?: LayoutPersistence;
    editorSizes = $state.raw<Record<string, number>>({});
    private selectedPrimary = $state('Explorer');
    private selectedSecondary = $state('Settings');
    private primaryVisible = $derived(this.runtime.isVisible('primary-sidebar'));
    private secondaryVisible = $derived(this.runtime.isVisible('secondary-sidebar'));
    private bottomVisible = $derived(this.runtime.isVisible('bottom-panel'));
    private sidebarPosition = $derived(
        this.runtime.childIds('workbench')[0] === 'primary-sidebar'
            ? ('left' as const)
            : ('right' as const)
    );

    get position(): 'left' | 'right' {
        return this.sidebarPosition;
    }
    set position(value: 'left' | 'right') {
        this.runtime.reorder(
            'workbench',
            value === 'left'
                ? ['primary-sidebar', 'main', 'secondary-sidebar']
                : ['main', 'primary-sidebar', 'secondary-sidebar']
        );
    }
    get primaryView(): string | null {
        return this.primaryVisible ? this.selectedPrimary : null;
    }
    set primaryView(value: string | null) {
        if (value !== null) {
            this.selectedPrimary = value;
            this.runtime.expand('primary-sidebar');
        }
        this.runtime.setHidden('primary-sidebar', value === null);
    }
    get secondaryView(): string | null {
        return this.secondaryVisible ? this.selectedSecondary : null;
    }
    set secondaryView(value: string | null) {
        if (value !== null) {
            this.selectedSecondary = value;
            this.runtime.expand('secondary-sidebar');
        }
        this.runtime.setHidden('secondary-sidebar', value === null);
    }
    get panelVisible(): boolean {
        return this.bottomVisible;
    }
    set panelVisible(value: boolean) {
        if (value) this.runtime.expand('bottom-panel');
        else this.bench.maximized = false;
        this.runtime.setHidden('bottom-panel', !value);
    }
    initialize(storage?: LayoutStorage) {
        if (storage?.initial !== undefined && !this.restore(storage.initial))
            throw Error('Invalid stored layout');
        this.persistence = new LayoutPersistence(storage, this.snapshot(), () =>
            this.bench.notify(this.bench.prefs.t('layout.saveError'))
        );
    }
    snapshot(): WorkbenchLayoutSnapshot {
        return {
            version: 1,
            editor: serializeEditorWorkspace(
                this.bench.runtime.manager.state,
                this.bench.runtime.registry
            ),
            shell: this.runtime.snapshot(),
            primaryView: this.selectedPrimary,
            secondaryView: this.selectedSecondary,
            panelView: this.bench.panelTab,
            editorDirection: this.bench.direction,
            panelMaximized: this.panelVisible && this.bench.maximized,
        };
    }
    restore(value: unknown): boolean {
        const valid = parseWorkbenchLayout(value);
        if (!valid) return false;
        if (valid.editor !== undefined && !this.bench.runtime.manager.restore(valid.editor))
            return false;
        this.runtime.restore(valid.shell);
        this.selectedPrimary = valid.primaryView;
        this.selectedSecondary = valid.secondaryView;
        this.bench.panelTab = valid.panelView;
        this.bench.direction = valid.editorDirection;
        this.bench.maximized = valid.panelMaximized;
        this.scheduleSave();
        return true;
    }
    scheduleSave() {
        return this.persistence?.request(this.snapshot()) ?? true;
    }
    get persistent() {
        return this.persistence?.available ?? false;
    }
    async flush(): Promise<boolean> {
        await tick();
        const tree = projectWorkbenchLayout(
            this.runtime.snapshot(),
            this.bench.groups.map((group) => group.id),
            this.bench.direction,
            this.panelVisible && this.bench.maximized,
            this.editorWeights(),
            this.bench.runtime.manager.layout
        );
        if (tree)
            for (const [id, group, element] of [
                ['workbench', this.outer, this.outerElement],
                ['main', this.inner, this.innerElement],
                ['editor', this.groups, this.groupsElement],
            ] as const) {
                const node = findLayoutNode(tree, id);
                if (group && element && node?.kind === 'split')
                    this.captureSizes(
                        id,
                        node.children.map((child) => child.id),
                        group.getLayout(),
                        node.direction === 'horizontal' ? element.clientWidth : element.clientHeight
                    );
            }
        if (!this.scheduleSave()) return false;
        return (await this.persistence?.flush()) ?? true;
    }
    dispose() {
        this.persistence?.dispose();
    }
    collapse(id: 'primary-sidebar' | 'secondary-sidebar' | 'bottom-panel') {
        if (!['primary-sidebar', 'secondary-sidebar', 'bottom-panel'].includes(id)) return false;
        if (id === 'bottom-panel') this.bench.maximized = false;
        return this.runtime.collapse(id);
    }
    expand(id: 'primary-sidebar' | 'secondary-sidebar' | 'bottom-panel') {
        return (
            ['primary-sidebar', 'secondary-sidebar', 'bottom-panel'].includes(id) &&
            this.runtime.expand(id)
        );
    }
    captureSizes = (id: string, ids: string[], sizes: number[], extent: number) => {
        if (extent <= 0 || !Number.isFinite(extent)) return;
        if (id.startsWith('editor-split:') || id.startsWith('editor-root:')) {
            this.bench.runtime.manager.captureLayout(id, ids, sizes, extent);
        } else if (id === 'editor') {
            const expected = this.bench.groups.map((group) => 'editor-group:' + group.id);
            if (
                sizes.length !== ids.length ||
                ids.length !== expected.length ||
                ids.some((key, index) => key !== expected[index]) ||
                sizes.some((size) => !Number.isFinite(size) || size <= 0 || size > 100)
            )
                return;
            const current = this.editorSizes;
            if (
                ids.some((key, index) => Math.abs((current[key] ?? 0) - sizes[index]) > 0.01) ||
                Object.keys(current).length !== ids.length
            )
                this.editorSizes = Object.fromEntries(ids.map((key, index) => [key, sizes[index]]));
        } else if (!(id === 'main' && this.bench.maximized))
            this.runtime.captureSizes(id, ids, sizes, extent);
    };
    editorWeights(): Record<string, number> {
        const ids = this.bench.groups.map((group) => 'editor-group:' + group.id);
        const known = ids.filter((id) => this.editorSizes[id] !== undefined);
        const total = known.reduce((sum, id) => sum + this.editorSizes[id], 0);
        return Object.fromEntries(
            ids.map((id) => [
                id,
                total && this.editorSizes[id] !== undefined
                    ? (((this.editorSizes[id] / total) * known.length) / ids.length) * 100
                    : 100 / ids.length,
            ])
        );
    }
    /** Canonical shell tree, including measured sizes; editor sessions are owned separately. */
    resetSplit(id: string) {
        this.runtime.resetSplit(id);
    }
    renderSnapshot() {
        return this.runtime.renderSnapshot();
    }
    shellSnapshot() {
        return this.runtime.snapshot();
    }
    /** Bridge the existing size API to the instance's recursively mounted groups. */
    registerGroup = (id: string, group: PaneGroup, element: HTMLElement): (() => void) => {
        const key =
            id === 'workbench'
                ? 'outer'
                : id === 'main'
                  ? 'inner'
                  : id === 'editor'
                    ? 'groups'
                    : undefined;
        if (!key) return () => {};
        const elementKey =
            key === 'outer' ? 'outerElement' : key === 'inner' ? 'innerElement' : 'groupsElement';
        this[key] = group;
        this[elementKey] = element;
        return () => {
            if (this[key] !== group) return;
            this[key] = undefined;
            this[elementKey] = undefined;
        };
    };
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
        this.bench.view = hidden ? null : (this.bench.view ?? this.selectedPrimary);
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
        this.bench.auxiliary = next ? null : (this.bench.auxiliary ?? this.selectedSecondary);
        return next;
    }
    toggleMenuBarVisibility = () => !(this.bench.prefs.menu = !this.bench.prefs.menu);
    toggleActivityBarVisibility = () => this.setActivityBar(this.bench.prefs.activity);
    toggleStatusBarVisibility = () => this.setStatusBar(this.bench.prefs.status);
    toggleSidebarVisibility = () => this.setSideBar(!!this.bench.view);
    togglePanelVisibility = () => this.setPanel(this.bench.panel);
    togglePanelMaximized = () => (this.bench.maximized = !this.bench.maximized);
    reset = () => {
        this.mode = 'normal';
        this.runtime.reset();
        this.editorSizes = {};
        this.bench.view = 'Explorer';
        this.bench.auxiliary = null;
        this.position = 'left';
        this.setEditorGroupDirection('horizontal');
        this.bench.panel = false;
        this.bench.maximized = false;
        this.bench.prefs.update({ menu: true, verticalMenu: false, activity: true, status: true });
        this.scheduleSave();
    };
}

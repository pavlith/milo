import { get } from 'svelte/store';
import { SvelteMap, SvelteSet } from 'svelte/reactivity';
import type { Component } from 'svelte';
import type { Command } from '../extensions/contributions.svelte';
import { contributionKey } from '../extensions/contributions.svelte';
import type { WorkbenchState } from './state.svelte';
import type { ActionIcon } from '../../runtime/actions/registry';
import { activeTab } from '../../runtime/editors/model';
import type { Activity as RuntimeActivity } from '../../runtime/contributions';
import Icon from '../icons/Icon.svelte';
import {
    activitySecondaryView,
    defaultViewState,
    loadViewState,
    saveViewState,
    sidebarLayout,
    moveSidebarView,
    type ViewState,
} from '../../desktop/components/sidebar-views';

export interface Activity {
    id: string;
    title: string;
    icon?: string | Component<{ class?: string }>;
    order?: number;
    run?: (bench: WorkbenchState) => void;
}

/** File-host aliases and preferences over the canonical contribution runtime. */
export class ActivityBar {
    private revision = $state(0);
    private aliases = new WeakMap<RuntimeActivity, string>();
    private disposers = new Map<string, () => void>();
    hidden = new SvelteSet<string>();
    context = new SvelteMap<string, Command>();
    viewState = $state.raw(defaultViewState());
    constructor(private bench: WorkbenchState) {
        bench.lifetime.add(
            bench.runtime.contributions.activities.subscribe(() => {
                this.revision++;
            })
        );
    }
    initialize() {
        this.viewState = loadViewState(this.bench.preferences);
    }
    updateState = (state: ViewState) => {
        this.viewState = state;
        saveViewState(this.bench.preferences, state);
    };
    id(item: RuntimeActivity) {
        const view = this.bench.extensions.runtimeViews.find((view) => view.activity === item.id);
        const alias = view && this.bench.extensions.viewID(view);
        return this.aliases.get(item) ?? (alias && alias !== view?.id ? alias : item.id);
    }
    get runtimeItems() {
        this.revision;
        return get(this.bench.runtime.contributions.activities).filter((item) => {
            const id = this.id(item);
            return (
                (id !== 'Explorer' || this.bench.builtin.enabled('builtInExplorerActivityItem')) &&
                (id !== 'Search' || this.bench.builtin.enabled('builtInSearchActivityItem'))
            );
        });
    }
    get visibleItems() {
        return this.runtimeItems.filter((item) => !this.hidden.has(this.id(item)));
    }
    get items(): Activity[] {
        return this.runtimeItems.map((item) => ({
            id: this.id(item),
            order: item.order,
            title: this.bench.translate(item.title),
            icon: item.icon as Activity['icon'],
            run: item.action
                ? () => {
                      void this.bench.runtime.actions.invoke(item.action!, item.owner);
                  }
                : undefined,
        }));
    }
    get activeTab() {
        const state = this.bench.editorState.state;
        return activeTab(state.groups.find((group) => group.id === state.focusedGroupId));
    }
    get sidebars() {
        return sidebarLayout(
            this.bench.extensions.runtimeViews,
            this.runtimeItems,
            this.viewState,
            this.bench.runtime.actions.context(),
            this.activeTab
        );
    }
    getAll() {
        return this.items.filter((item) => !this.hidden.has(item.id));
    }
    add(data: Activity | Activity[], active = false) {
        for (const item of Array.isArray(data) ? data : [data]) {
            this.disposers.get(item.id)?.();
            const registry = this.bench.runtime.contributions;
            const existing = this.runtimeItems.find((entry) => this.id(entry) === item.id);
            const owner = existing?.owner ?? 'ide.activity';
            const id = existing?.id ?? owner + '.' + contributionKey(item.id);
            const action = item.run ? { id: id + '.activityRun' } : existing?.action;
            const customIcon = item.icon;
            const icon: ActionIcon | undefined = !customIcon
                ? undefined
                : typeof customIcon === 'string'
                  ? (internals) => Icon(internals, { icon: customIcon, size: 20 })
                  : (internals, props) =>
                        customIcon(internals, {
                            class: typeof props.class === 'string' ? props.class : undefined,
                        });
            const release = registry.activate(owner, (add) => {
                if (item.run && action)
                    add(
                        'action',
                        { id: action.id, title: item.title },
                        { run: () => item.run?.(this.bench) }
                    );
                if (!existing)
                    add('activity', { id, title: item.title, order: item.order, action }, { icon });
            });
            const { icon: previousIcon, ...previous } = existing ?? { icon: undefined };
            if (existing)
                registry.update(
                    owner,
                    'activity',
                    { ...previous, id, title: item.title, order: item.order ?? existing.order, action },
                    { icon: icon ?? existing.icon }
                );
            const updated = get(registry.activities).find((entry) => entry.id === id)!;
            this.aliases.set(updated, item.id);
            this.disposers.set(item.id, () => {
                if (existing && get(registry.activities).find((entry) => entry.id === id) === updated)
                    registry.update(
                        owner,
                        'activity',
                        { ...previous, id, title: existing.title },
                        { icon: previousIcon }
                    );
                void release();
            });
            this.hidden.delete(item.id);
            if (active) this.setActive(item.id);
        }
    }
    remove(ids: string | string[]) {
        for (const id of Array.isArray(ids) ? ids : [ids]) {
            this.disposers.get(id)?.();
            this.disposers.delete(id);
            this.hidden.add(id);
            if (this.bench.view === id) this.bench.view = null;
        }
    }
    setActive(id?: string) {
        this.bench.view = id ?? null;
    }
    isSelected = (item: RuntimeActivity) => {
        const view = activitySecondaryView(item, this.sidebars.secondary);
        return item.secondaryView
            ? !!view && this.bench.auxiliary === this.bench.extensions.viewID(view)
            : this.bench.view === this.id(item);
    };
    locationFor = (item: RuntimeActivity) =>
        item.secondaryView
            ? ('secondary' as const)
            : this.sidebars.primary.has(item.id)
              ? ('primary' as const)
              : this.sidebars.secondary.some((view) => view.activity === item.id)
                ? ('secondary' as const)
                : undefined;
    select = (item: RuntimeActivity) => {
        this.bench.events.emit('activity', this.id(item));
        if (item.action) {
            void this.bench.runtime.actions.invoke(item.action, item.owner);
            return;
        }
        if (item.secondaryView) {
            const view = activitySecondaryView(item, this.sidebars.secondary);
            if (view)
                this.bench.auxiliary = this.isSelected(item) ? null : this.bench.extensions.viewID(view);
        } else if (this.locationFor(item) === 'secondary') {
            const view = this.sidebars.secondary.find((view) => view.activity === item.id);
            if (view) this.bench.auxiliary = this.bench.extensions.viewID(view);
        } else this.bench.view = this.bench.view === this.id(item) ? null : this.id(item);
    };
    toggleBar(id: string) {
        const item = this.runtimeItems.find((item) => this.id(item) === id);
        if (item) this.select(item);
    }
    relocate = (id: string) => {
        const target = this.sidebars.moves.get(id);
        const view = this.bench.extensions.runtimeViews.find((view) => view.id === id);
        if (!target || !view?.activity) return;
        this.updateState(moveSidebarView(this.viewState, id, target));
        if (target === 'secondary') this.bench.auxiliary = this.bench.extensions.viewID(view);
        else this.bench.view = this.id(this.runtimeItems.find((item) => item.id === view.activity)!);
    };
    selectSecondary(id: string) {
        const view = this.sidebars.secondary.find((view) => view.id === id);
        if (view) this.bench.auxiliary = this.bench.extensions.viewID(view);
    }
    toggleContextMenuChecked(id: string) {
        if (!this.hidden.delete(id)) {
            this.hidden.add(id);
            if (this.bench.view === id) this.bench.view = null;
        }
    }
    addContextMenu(input: Command | Command[]) {
        for (const item of Array.isArray(input) ? input : [input]) this.context.set(item.id, item);
    }
    removeContextMenu(input: string | string[]) {
        for (const id of Array.isArray(input) ? input : [input]) this.context.delete(id);
    }
    onClick(fn: (id: string) => void) {
        return this.bench.events.on('activity', fn);
    }
    onChange(fn: (id: string | null) => void) {
        return this.bench.events.on('view', fn);
    }
    reset() {
        for (const dispose of this.disposers.values()) dispose();
        this.disposers.clear();
        this.hidden.clear();
        this.context.clear();
        this.updateState(defaultViewState());
        this.bench.view = 'Explorer';
    }
}

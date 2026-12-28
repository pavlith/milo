import type { Component } from "svelte";
import { get, readonly, writable } from "svelte/store";
import type { EditorManager } from "./editors/manager.ts";
import type { EditorTab } from "./editors/model.ts";
import { EditorRegistry, type EditorRegistration } from "./editors/registry.ts";
import type { DisplayText } from "./model/text.ts";
import type { SurfaceRetention } from "./shared/surface-cache.ts";
import type { ViewRefresh } from "./shared/view-refresh.ts";
import { createContributedDialog, type ContributedDialog } from "./shared/contributed-dialog.ts";
import { MenuRegistry, type MenuRegistration } from "./menu.ts";
import {
    validID,
    type Action,
    type ActionContext,
    type ActionIcon,
    type ActionRegistry,
    type Reference,
} from "./actions/registry.ts";
import type { Provider, SearchRegistry } from "./search/registry.ts";

interface Entry {
    id: string;
    owner: string;
    order?: number;
}

interface Labeled extends Entry {
    title: DisplayText;
    icon?: ActionIcon;
}

export interface Activity extends Labeled {
    /** Optional cancellable warmup on navigation intent. */
    preload?: (signal: AbortSignal) => void;
    placement?: "footer";
    actions?: readonly SidebarAction[];
    /** A view from the same owner whose visibility this activity toggles. */
    secondaryView?: string;
    action?: Reference;
}

export type ViewLocation = "primary" | "secondary" | "overlay";
export type ViewAction = Reference;
export type ViewProvider = ContributionComponent;
export interface ViewContext {
    location: ViewLocation;
    activity?: string;
    actionContext: ActionContext;
    activeTab?: EditorTab;
}

export interface SidebarAction {
    id: string;
    action: Reference;
    resolveAction?: () => Reference;
    placement: "header" | "create" | "inline" | "overflow";
    title?: DisplayText;
    icon?: ActionIcon;
    order?: number;
    visibility?: "always" | "hover-focus";
    destructive?: boolean;
    when?: (context: ActionContext) => boolean;
}

interface ViewEntry extends Labeled {
    actions?: readonly SidebarAction[];
    when?: (context: ViewContext) => boolean;
}

export interface NavigationView extends ViewEntry {
    kind: "navigation";
    activity: string;
    action: ViewAction;
    region?: never;
    isActive?: (tab?: EditorTab) => boolean;
}

type ViewPlacement =
    | { region: "primary"; activity: string; movable?: boolean }
    | {
          region: "secondary";
          activity?: never;
          movable?: never;
          /** Let the sole view supply the trailing header action. */
          hideContainerClose?: boolean;
      }
    | { region: "overlay"; activity?: never; movable?: never };

interface SurfaceOptions extends SurfaceRetention, Pick<ViewEntry, "actions"> {
    refresh?: ViewRefresh;
}

export type ComponentView = ViewEntry & SurfaceOptions & {
    kind: "custom";
    action?: never;
    /** Fill available sidebar height when expanded (e.g. a chat transcript). */
    fill?: boolean;
} & ViewPlacement & ViewProvider;

export type ViewDescriptor = NavigationView | ComponentView;
export type View = ViewDescriptor;

export interface ViewContainer {
    id: string;
    location: Exclude<ViewLocation, "overlay">;
    title: DisplayText;
    views: readonly ViewDescriptor[];
    owner?: string;
    actions?: readonly SidebarAction[];
}

export interface HeaderAction extends Labeled {
    action: Reference;
    controls?: string;
    pressed?: () => boolean;
    mobileDestination?: string;
}

export type ContributionComponent<Props extends Record<string, unknown> = Record<string, never>> =
    | { component: Component<Props>; load?: never }
    | { component?: never; load: () => Promise<{ default: Component<Props> }> };

export type DialogProps = {
    resource?: string;
    setStatus: (dirty: boolean, saving: boolean) => void;
    setHeight: (height: number) => void;
    requestClose: () => void;
    complete: () => void;
};
export type DialogContribution = Labeled & { compact?: boolean } & ContributionComponent<DialogProps>;

export type MobileDestination = Labeled & {
    placement: "primary" | "screen";
} & ContributionComponent;

export type PanelProps = { visible: boolean; toolbar?: HTMLDivElement };

export interface PanelTab extends Omit<Labeled, "owner">, SurfaceOptions {
    owner?: string;
    toolbar?: boolean;
}

export type Panel = PanelTab & Entry & ContributionComponent<PanelProps>;

export interface EditorStatus {
    title: DisplayText;
    group?: number;
    dirty?: boolean;
}

export type StatusItem = Labeled & {
    align?: "start" | "end";
    pinned?: boolean;
} & ContributionComponent;

type Editor = EditorRegistration & Entry;
type ActionDefinition = Omit<Action, "title"> & { title: DisplayText; formatTitle?: Exclude<Action["title"], string> };
export type SettingsPageProps = {
    section?: string;
    group?: string;
    active?: boolean;
    setStatus?: (dirty: boolean, saving: boolean) => void;
    requestClose?: () => void;
};
export type SettingsField = {
    id: string;
    title: DisplayText;
    description?: DisplayText;
    options?: readonly DisplayText[];
};
export type SettingsPage = Labeled & {
    pluginName: DisplayText;
    description?: DisplayText;
    category?: "core" | "plugin";
    sections?: readonly (SettingsField & { fields?: readonly SettingsField[] })[];
} & ContributionComponent<SettingsPageProps>;

type Definitions = {
    settingsPage: SettingsPage;
    activity: Activity;
    view: View;
    editor: Editor;
    dialog: DialogContribution;
    menu: MenuRegistration;
    headerAction: HeaderAction;
    mobileDestination: MobileDestination;
    panel: Panel;
    statusItem: StatusItem;
    action: ActionDefinition;
    searchProvider: Provider;
};

type RuntimeKey =
    | "preload"
    | "icon"
    | "isActive"
    | "when"
    | "component"
    | "refresh"
    | "load"
    | "pressed"
    | "describe"
    | "canEvict"
    | "prepareEviction"
    | "canRestore"
    | "createSession"
    | "visible"
    | "enabled"
    | "checked"
    | "formatTitle"
    | "available"
    | "validate"
    | "run"
    | "query";

type Metadata<T> = T extends Entry ? Omit<T, RuntimeKey | "owner" | "ownerId"> : never;
type Runtime<T> = T extends Entry ? Pick<T, Extract<RuntimeKey, keyof T>> : never;
type Definition<K, T> = T extends Entry ? [kind: K, metadata: Metadata<T>, runtime: Runtime<T>] : never;
type Registration = {
    [K in keyof Definitions]: Definition<K, Definitions[K]>;
}[keyof Definitions];

export type RegisterContribution = (...registration: Registration) => void;

type Dispose = () => Promise<boolean>;
interface Handle {
    kind: keyof Definitions;
    id: string;
    release: () => void;
}

// Preserve the key across metadata updates, but replace it on re-registration
// even when removal and addition are batched into one render.
const registrations = new WeakMap<object, string>();
let generation = 0;
export function surfaceKey(entry: { id: string; owner?: string }) {
    return registrations.get(entry) ?? JSON.stringify([entry.owner, entry.id]);
}

function orderedRegistry<T extends Entry>(compareTies = (_a: T, _b: T) => 0) {
    const entries = new Map<string, { value: T }>();
    const { subscribe, set } = writable<readonly T[]>([]);
    const publish = () =>
        set(
            [...entries.values()]
                .map(({ value }) => value)
                .sort((a, b) => (a.order ?? 0) - (b.order ?? 0) || compareTies(a, b))
        );
    return {
        subscribe,
        update(definition: T) {
            const entry = entries.get(definition.id);
            if (!entry || entry.value.owner !== definition.owner) return false;
            const previous = entry.value;
            entry.value = Object.freeze({ ...definition });
            registrations.set(entry.value, registrations.get(previous)!);
            publish();
            return true;
        },
        register(definition: T) {
            if (entries.has(definition.id))
                throw new Error(`Duplicate contribution ID: ${definition.id}`);
            const entry = { value: Object.freeze({ ...definition }) };
            registrations.set(entry.value, JSON.stringify([definition.owner, definition.id, ++generation]));
            entries.set(definition.id, entry);
            publish();
            return () => {
                if (entries.get(definition.id) !== entry) return;
                entries.delete(definition.id);
                publish();
            };
        },
    };
}

export type ViewRegistry = Pick<ReturnType<typeof orderedRegistry<ViewDescriptor>>, "subscribe">;

export class ContributionRegistry {
    readonly settingsPages = orderedRegistry<SettingsPage>((a, b) => (a.id < b.id ? -1 : Number(a.id !== b.id)));
    readonly activities = orderedRegistry<Activity>();
    #views = orderedRegistry<ViewDescriptor>();
    readonly views: ViewRegistry = this.#views;
    #dialogs = orderedRegistry<DialogContribution>();
    #activeDialog = writable<ContributedDialog | undefined>(undefined);
    readonly activeDialog = readonly(this.#activeDialog);
    readonly editors = new EditorRegistry();
    readonly menus = new MenuRegistry();
    readonly headerActions = orderedRegistry<HeaderAction>();
    readonly mobileDestinations = orderedRegistry<MobileDestination>();
    readonly panels = orderedRegistry<Panel>();
    readonly statusItems = orderedRegistry<StatusItem>();

    #owners = new Map<string, Set<Handle>>();
    #busy = new Set<string>();
    #unmounted = false;
    #editorManager?: EditorManager;

    readonly actions: ActionRegistry;
    readonly searches: SearchRegistry;

    constructor(actions: ActionRegistry, searches: SearchRegistry) {
        this.actions = actions;
        this.searches = searches;
    }

    openDialog(owner: string, id: string, resource?: string): boolean {
        if (this.#unmounted || this.#busy.has(owner) || get(this.activeDialog)) return false;
        const entry = get(this.#dialogs).find((item) => item.id === id && item.owner === owner);
        if (!entry) return false;
        const dialog = createContributedDialog(entry, resource, () => {
            if (get(this.activeDialog) === dialog) this.#activeDialog.set(undefined);
        });
        this.#activeDialog.set(dialog);
        return true;
    }

    handoffDialog(source: DialogProps, ref: Reference, owner: string, signal: AbortSignal): Promise<boolean> {
        const dialog = get(this.#activeDialog);
        if (!dialog || dialog.props.requestClose !== source.requestClose ||
            dialog.props.setStatus !== source.setStatus || signal.aborted || this.#unmounted ||
            !this.actions.lookup(ref.id)?.dialogHandoff) return Promise.resolve(false);
        return dialog.handoff(() => this.actions.invoke(ref, owner, { signal, dialogHandoff: true }));
    }

    requestDialogClose(): Promise<boolean> {
        return get(this.activeDialog)?.requestClose() ?? Promise.resolve(true);
    }

    bindEditorManager(manager: EditorManager) {
        if (manager.registry !== this.editors || this.#editorManager)
            throw new Error("Invalid contribution editor manager");
        this.#editorManager = manager;
    }

    register(owner: string, ...registration: Registration): Dispose {
        return this.activate(owner, (add) => add(...registration));
    }

    activate(owner: string, setup: (add: RegisterContribution) => void): Dispose {
        if (this.#unmounted || !validID(owner) || this.#busy.has(owner))
            throw new Error(`Unavailable contribution owner: ${owner}`);
        const handles: Handle[] = [];
        this.#busy.add(owner);
        let accepting = true;
        try {
            const add: RegisterContribution = (...registration) => {
                if (!accepting) throw new Error("Contribution registration has ended");
                const [kind, { id }] = registration;
                if (!validID(id) || !id.startsWith(owner + ".")) {
                    throw new Error(`Contribution ID must be namespaced by its owner: ${id}`);
                }
                handles.push({ kind, id, release: this.#register(owner, registration) });
            };
            const activate = () => {
                try {
                    setup(add);
                } catch (error) {
                    for (const handle of handles.reverse()) handle.release();
                    throw error;
                }
            };
            if (this.#editorManager) this.#editorManager.withoutOpening(activate);
            else activate();
        } finally {
            accepting = false;
            this.#busy.delete(owner);
        }
        if (handles.length) {
            const owned = this.#owners.get(owner) ?? new Set();
            for (const handle of handles) owned.add(handle);
            this.#owners.set(owner, owned);
        }
        return () => this.#dispose(owner, handles);
    }

    // Only the terminal shell teardown may use this method. Normal owner
    // deactivation continues to protect dirty editors via closeMatching.
    releaseOnUnmount(): void {
        if (this.#unmounted) return;
        this.#unmounted = true;
        get(this.activeDialog)?.close();
        const handles = [...this.#owners.values()].flatMap((owned) => [...owned]);
        for (const owned of this.#owners.values()) owned.clear();
        this.#owners.clear();
        for (const handle of handles.reverse()) handle.release();
    }

    removeOwner(owner: string): Promise<boolean> {
        return this.#dispose(owner, [...(this.#owners.get(owner) ?? [])]);
    }

    async #dispose(owner: string, handles: readonly Handle[]): Promise<boolean> {
        if (this.#unmounted) return true;
        if (this.#busy.has(owner)) return false;
        const owned = this.#owners.get(owner);
        const live = handles.filter((handle) => owned?.has(handle));
        if (!owned || !live.length) return true;
        const release = () => {
            for (const handle of live.toReversed()) {
                if (owned.delete(handle)) handle.release();
            }
            if (!owned.size) this.#owners.delete(owner);
        };
        const editors = new Set(live.filter(({ kind }) => kind === "editor").map(({ id }) => id));
        this.#busy.add(owner);
        try {
            const dialog = get(this.activeDialog);
            if (dialog?.entry.owner === owner && live.some(({ kind, id }) => kind === "dialog" && id === dialog.entry.id)) {
                if (!(await dialog.requestClose())) return false;
            }
            if (editors.size && this.#editorManager) {
                const matches = (tab: EditorTab) => tab.ownerId === owner && editors.has(tab.editorTypeId);
                return await this.#editorManager.closeMatching(matches, release);
            }
            release();
            return true;
        } finally {
            this.#busy.delete(owner);
        }
    }

    #view(owner: string, metadata: Metadata<View>, runtime: Runtime<View>): View {
        if (metadata.kind === 'navigation') {
            if ('component' in runtime || 'load' in runtime)
                throw new Error('Invalid navigation provider');
            return { ...metadata, ...runtime, owner };
        }
        const provider =
            'component' in runtime && typeof runtime.component === 'function'
                ? { component: runtime.component }
                : 'load' in runtime && typeof runtime.load === 'function'
                  ? { load: runtime.load }
                  : undefined;
        if (!provider) throw new Error('Missing view provider');
        return {
            ...metadata,
            ...provider,
            owner,
            icon: runtime.icon,
            when: runtime.when,
            refresh: 'refresh' in runtime ? runtime.refresh : undefined,
            canEvict: 'canEvict' in runtime ? runtime.canEvict : undefined,
            prepareEviction: 'prepareEviction' in runtime ? runtime.prepareEviction : undefined,
        };
    }

    /** Update a live presentation registration without replacing its lifetime/disposer. */
    update(
        owner: string,
        ...registration: Extract<
            Registration,
            ['activity' | 'view' | 'panel' | 'statusItem', unknown, unknown]
        >
    ): boolean {
        const [kind, metadata, runtime] = registration;
        if (
            this.#unmounted ||
            this.#busy.has(owner) ||
            !validID(owner) ||
            !metadata.id.startsWith(owner + '.') ||
            ![...(this.#owners.get(owner) ?? [])].some(
                (handle) => handle.kind === kind && handle.id === metadata.id
            )
        )
            return false;
        switch (kind) {
            case 'view':
                return this.#views.update(this.#view(owner, metadata, runtime));
            case 'activity':
                return this.activities.update({ ...metadata, ...runtime, owner });
            case 'panel':
                return this.panels.update({ ...metadata, ...runtime, owner } as Panel);
            case 'statusItem':
                return this.statusItems.update({ ...metadata, ...runtime, owner } as StatusItem);
        }
    }

    #register(owner: string, registration: Registration): () => void {
        const [kind, metadata, runtime] = registration;
        switch (kind) {
            case "settingsPage":
                return this.settingsPages.register({ ...metadata, ...runtime, owner });
            case "activity":
                return this.activities.register({ ...metadata, ...runtime, owner });
            case "view":
                return this.#views.register(this.#view(owner, metadata, runtime));
            case "dialog":
                return this.#dialogs.register({ ...metadata, ...runtime, owner } as DialogContribution);
            case "editor":
                return this.editors.register({ ...metadata, ...runtime, ownerId: owner } as EditorRegistration);
            case "menu":
                return this.menus.register({ ...metadata, ...runtime, owner } as MenuRegistration);
            case "headerAction":
                return this.headerActions.register({ ...metadata, ...runtime, owner });
            case "mobileDestination":
                return this.mobileDestinations.register({ ...metadata, ...runtime, owner } as MobileDestination);
            case "panel":
                return this.panels.register({ ...metadata, ...runtime, owner } as Panel);
            case "statusItem":
                return this.statusItems.register({ ...metadata, ...runtime, owner } as StatusItem);
            case "action":
                return this.actions.register({
                    ...metadata,
                    ...runtime,
                    title: runtime.formatTitle ?? metadata.title,
                    owner,
                });
            case "searchProvider":
                return this.searches.register({ ...metadata, ...runtime, owner });
        }
    }
}

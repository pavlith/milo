import { editorViewState, restoreEditorWorkspace } from './persistence.ts';
import { editorTopology, splitEditorTopology } from "./topology.ts";
import { capturePaneSizes } from "../../lib/layout/sizing.ts";
import { findLayoutNode, type LayoutDirection } from "../../lib/layout/model.ts";
import type { EditorContext, EditorFeedback, EditorOperation, EditorSession } from "./lifecycle.ts";
import {
    activeTab,
    editorWorkspace,
    emptyGroup,
    newEditorId,
    pinnedFirst,
    removeTabs,
    type CloseMode,
    type Direction,
    type EditorGroup,
    type EditorInput,
    type EditorTab,
    type EditorWorkspace,
    type OpenEditorOptions,
} from "./model.ts";
import type { EditorRegistry } from "./registry.ts";
import { resourceTitle } from "./resource-title.ts";

const historyLimit = 20;

interface SessionRecord {
    session?: EditorSession;
    context: EditorContext;
    revision: number;
    operating: boolean;
}

export class EditorManager {
    readonly instanceId = newEditorId();
    private listeners = new Set<(workspace: EditorWorkspace) => void>();
    private workspace: EditorWorkspace;
    private closed: (EditorInput & { pinned: boolean })[] = [];
    private sessions = new Map<string, SessionRecord>();
    private closing = false;
    private openingSuspended = false;
    private shuttingDown = false;
    private unmounted = false;
    private recentTabs: string[] = [];
    private navigation?: { groupId: string; order: string[]; index: number };
    private navigating = false;

    readonly registry: EditorRegistry;
    private readonly feedback?: EditorFeedback;

    constructor(registry: EditorRegistry, workspace = editorWorkspace(), feedback?: EditorFeedback) {
        this.registry = registry;
        this.workspace = workspace;
        this.feedback = feedback;
        const activeId = this.focusedGroup.activeId;
        if (activeId) this.recentTabs.push(activeId);
    }

    get state(): EditorWorkspace {
        return this.workspace;
    }

    get focusedGroup(): EditorGroup {
        return this.workspace.groups.find((group) => group.id === this.workspace.focusedGroupId)!;
    }

    get canReopen(): boolean {
        return this.closed.length > 0;
    }

    subscribe(listener: (workspace: EditorWorkspace) => void): () => void {
        this.listeners.add(listener);
        listener(this.workspace);
        return () => this.listeners.delete(listener);
    }

    withoutOpening(run: () => void): void {
        const previous = this.openingSuspended;
        this.openingSuspended = true;
        try {
            run();
        } finally {
            this.openingSuspended = previous;
        }
    }

    open(input: EditorInput, options: OpenEditorOptions = {}): EditorTab | undefined {
        if (this.openingSuspended || this.closing || this.shuttingDown) return;
        const group = this.group(options.groupId ?? this.workspace.focusedGroupId);
        const resolved = this.registry.resolve(input);
        if (!group || !resolved) return;

        const { registration, metadata } = resolved;
        const existing =
            registration.kind === "singleton"
                ? this.workspace.groups.flatMap((item) => item.tabs).find((tab) => tab.editorTypeId === registration.id)
                : options.newInstance
                  ? undefined
                  : group.tabs.find((tab) => tab.editorTypeId === registration.id && tab.resource === input.resource);
        if (existing) {
            this.focusTab(existing.id);
            if (!options.preview) this.promote(existing.id);
            return this.tab(existing.id);
        }

        const preview = options.preview === true && registration.preview !== false;
        const replaced = preview && group.tabs.find((tab) => tab.preview && !tab.pinned && !tab.dirty);
        const tab: EditorTab = {
            ...metadata,
            id: newEditorId(),
            ownerId: registration.ownerId,
            editorTypeId: registration.id,
            resource: input.resource,
            groupId: group.id,
            pinned: false,
            preview,
            dirty: false,
        };
        let tabs = [...group.tabs, tab];
        if (replaced) {
            tabs = group.tabs.map((item) => (item.id === replaced.id ? tab : item));
            this.disposeSession(replaced.id);
        }
        this.updateGroup({ ...group, tabs, activeId: tab.id }, group.id);
        return tab;
    }

    // A renderer may rename only the resource tab to which the host bound it.
    setResourceTitle(
        identity: Pick<EditorTab, "id" | "ownerId" | "editorTypeId" | "resource">,
        value: unknown,
        icon?: EditorTab["icon"]
    ): boolean {
        if (this.shuttingDown || this.unmounted) return false;
        const tab = this.tab(identity.id);
        const registration = this.registry.get(identity.editorTypeId);
        if (!tab || !tab.resource || tab.ownerId !== identity.ownerId ||
            tab.editorTypeId !== identity.editorTypeId || tab.resource !== identity.resource ||
            registration?.kind !== "resource" || registration.ownerId !== identity.ownerId) return false;
        const title = resourceTitle(value);
        if (!title) return false;
        const previous = tab.title;
        const nextIcon = icon ?? tab.icon;
        if (typeof previous !== "string" && previous.en === title.en && previous.ru === title.ru && tab.icon === nextIcon) return true;
        this.changeTab(tab.id, (item) => ({ ...item, title, icon: nextIcon }));
        return true;
    }

    // A renderer reports only its own resource tab's unsaved state. This
    // uses existing close feedback, not a remote save/discard capability.
    setResourceDirty(identity: Pick<EditorTab, "id" | "ownerId" | "editorTypeId" | "resource">, value: unknown): boolean {
        if (typeof value !== "boolean" || this.shuttingDown || this.unmounted) return false;
        const tab = this.tab(identity.id);
        const registration = this.registry.get(identity.editorTypeId);
        if (!tab || !tab.resource || tab.ownerId !== identity.ownerId || tab.editorTypeId !== identity.editorTypeId ||
            tab.resource !== identity.resource || registration?.kind !== "resource" || registration.ownerId !== identity.ownerId) return false;
        if (tab.dirty === value) return true;
        const record = this.sessions.get(tab.id);
        if (record) record.revision++;
        this.changeTab(tab.id, item => ({ ...item, dirty: value, preview: item.preview && !value }));
        return true;
    }

    // Promote a plugin's provisional route without replacing the live editor.
    canonicalizeDraft(
        identity: Pick<EditorTab, "id" | "ownerId" | "editorTypeId" | "resource">,
        resource: string
    ): EditorTab | undefined {
        if (this.openingSuspended || this.closing || this.shuttingDown || this.unmounted ||
            !resource || resource.startsWith("new:") || identity.resource !== "new:" + resource) return;
        const tab = this.tab(identity.id);
        const resolved = this.registry.resolve({ editorTypeId: identity.editorTypeId, resource });
        if (!tab || tab.ownerId !== identity.ownerId || tab.editorTypeId !== identity.editorTypeId ||
            tab.resource !== identity.resource || resolved?.registration.kind !== "resource" ||
            resolved.registration.ownerId !== tab.ownerId || resolved.registration.createSession) return;
        if (this.workspace.groups.some(group => group.tabs.some(other =>
            other.id !== tab.id && other.editorTypeId === tab.editorTypeId && other.resource === resource))) return;
        this.closed = this.closed.map(entry =>
            entry.editorTypeId === tab.editorTypeId && entry.resource === tab.resource
                ? { ...entry, resource } : entry);
        this.changeTab(tab.id, item => ({ ...item, resource }));
        return this.tab(tab.id);
    }

    openBeside(input: EditorInput): EditorTab | undefined {
        if (this.openingSuspended || this.closing || this.shuttingDown || !this.registry.resolve(input)) return;
        const other = this.workspace.groups.find((group) => group.id !== this.workspace.focusedGroupId);
        return this.open(input, { groupId: (other ?? this.addRightGroup()).id });
    }

    focusGroup(id: string): void {
        if (this.group(id) && this.workspace.focusedGroupId !== id)
            this.update({ ...this.workspace, focusedGroupId: id });
    }

    focusTab(id: string): void {
        const group = this.findGroup(id);
        if (!group) return;
        if (group.activeId === id) this.focusGroup(group.id);
        else this.updateGroup({ ...group, activeId: id }, group.id);
    }

    navigate(direction: Direction): void {
        const { id, tabs, activeId } = this.focusedGroup;
        if (tabs.length < 2 || !activeId) return;
        if (!this.navigation || this.navigation.groupId !== id) {
            const live = new Set(tabs.map((tab) => tab.id));
            const order = [...new Set([activeId, ...this.recentTabs.filter((tab) => live.has(tab)), ...live])];
            this.navigation = { groupId: id, order, index: 0 };
        }
        const navigation = this.navigation;
        navigation.index = (navigation.index + direction + navigation.order.length) % navigation.order.length;
        this.navigating = true;
        try {
            this.focusTab(navigation.order[navigation.index]);
        } finally {
            this.navigating = false;
        }
    }

    endNavigation(): void {
        this.navigation = undefined;
    }

    get layout() {
        return editorTopology(this.workspace.groups, this.workspace.layout);
    }

    /** Create an independent session in a new nested group beside the focused group. */
    split(direction: LayoutDirection): void {
        if ((direction !== "horizontal" && direction !== "vertical") || this.closing || this.shuttingDown || this.workspace.groups.length >= 32) return;
        const source = this.focusedGroup;
        const group = emptyGroup(newEditorId());
        const layout = splitEditorTopology(this.layout, source.id, group.id, direction);
        this.update({ ...this.workspace, groups: [...this.workspace.groups, group], layout });
        const tab = activeTab(source);
        if (tab && this.registry.get(tab.editorTypeId)?.kind === "resource" && this.open(tab, { groupId: group.id })) return;
        this.focusGroup(group.id);
    }

    setLayoutDirection(direction: LayoutDirection): void {
        if (
            (direction !== "horizontal" && direction !== "vertical") ||
            this.closing ||
            this.shuttingDown
        )
            return;
        const layout = this.layout;
        if (layout.root.kind !== "split" || layout.root.direction === direction) return;
        this.update({ ...this.workspace, layout: { ...layout, root: { ...layout.root, direction } } });
    }

    resetLayoutSplit(id: string): void {
        const node = findLayoutNode(this.layout.root, id);
        if (node?.kind !== "split") return;
        this.captureLayout(id, node.children.map(child => child.id), node.children.map(() => 100 / node.children.length), 100);
    }

    captureLayout(id: string, ids: string[], sizes: number[], extent: number): void {
        if (this.closing || this.shuttingDown || this.workspace.maximizedGroupId) return;
        const current = this.layout;
        const layout = capturePaneSizes(current, id, ids, sizes, extent);
        if (layout && layout !== current) this.update({ ...this.workspace, layout });
    }

    focusOtherGroup(): void {
        const groups = this.workspace.groups;
        const index = groups.findIndex(group => group.id === this.workspace.focusedGroupId);
        if (groups.length > 1) this.focusGroup(groups[(index + 1) % groups.length].id);
    }

    moveToOtherGroup(id: string): void {
        if (this.closing || this.shuttingDown) return;
        const source = this.findGroup(id);
        if (!source) return;
        const target = this.workspace.groups.find((group) => group !== source) ?? this.addRightGroup();
        this.moveTab(id, target.id);
    }

    moveTab(id: string, targetId: string, beforeId?: string): void {
        if (this.closing || this.shuttingDown) return;
        const source = this.findGroup(id);
        const target = this.group(targetId);
        const tab = source?.tabs.find((item) => item.id === id);
        if (!source || !target || !tab || id === beforeId) return;

        const tabs = target.tabs.filter((item) => item.id !== id);
        const before = tabs.findIndex((item) => item.id === beforeId);
        if (source === target) {
            tabs.splice(before < 0 ? tabs.length : before, 0, tab);
            this.reorder(
                targetId,
                tabs.map((item) => item.id)
            );
            this.focusTab(id);
            return;
        }

        tabs.splice(before < 0 ? tabs.length : before, 0, {
            ...tab,
            groupId: targetId,
            preview: tab.preview && !tabs.some((item) => item.preview),
        });
        const groups = this.workspace.groups.map((group) =>
            group === source ? removeTabs(group, new Set([id])) : group === target ? { ...target, tabs: pinnedFirst(tabs), activeId: id } : group
        );
        this.updateAfterRemoval(groups, targetId);
    }

    toggleMaximizeGroup(id: string): boolean {
        if (this.closing || this.shuttingDown || this.workspace.groups.length < 2 || !this.group(id)) return false;
        const next = { ...this.workspace, focusedGroupId: id };
        if (next.maximizedGroupId === id) delete next.maximizedGroupId;
        else next.maximizedGroupId = id;
        this.update(next);
        return true;
    }

    mergeGroups(targetId = this.workspace.focusedGroupId): boolean {
        if (this.closing || this.shuttingDown) return false;
        const target = this.group(targetId);
        const sources = this.workspace.groups.filter((group) => group !== target);
        if (!target || !sources.length) return false;
        const hasPreview = target.tabs.some((tab) => tab.preview);
        let preview = hasPreview;
        const moved = sources.flatMap(source => source.tabs).map((tab) => {
            const keepPreview = tab.preview && !preview;
            preview ||= keepPreview;
            return { ...tab, groupId: target.id, preview: keepPreview };
        });
        const tabs = pinnedFirst([...target.tabs, ...moved]);
        const activeId = target.activeId ?? sources[0].activeId ?? tabs[0]?.id ?? null;
        this.update({ ...this.workspace, groups: [{ ...target, tabs, activeId }], focusedGroupId: target.id });
        return true;
    }

    closeGroup(id: string): Promise<boolean> {
        const group = this.group(id);
        const other = this.workspace.groups.find((item) => item !== group);
        if (!group || !other) return Promise.resolve(false);

        // Group closing is a bulk operation. Preserve its pinned tabs in the remaining group.
        const targets = group.tabs.filter((tab) => !tab.pinned);
        return this.protectClose(targets, () => {
            const remaining = this.group(other.id)!;
            const pinned = this.group(id)!
                .tabs.filter((tab) => tab.pinned)
                .map((tab) => ({ ...tab, groupId: other.id }));
            const tabs = pinnedFirst([...remaining.tabs, ...pinned]);
            const activeId = remaining.activeId ?? tabs[0]?.id ?? null;
            this.rememberClosed(targets, group);
            for (const tab of targets) this.disposeSession(tab.id);
            this.update({ ...this.workspace, groups: this.workspace.groups.filter(item => item.id !== id).map(item => item.id === other.id ? { ...remaining, tabs, activeId } : item), focusedGroupId: other.id });
        });
    }

    private addRightGroup(): EditorGroup {
        const right = emptyGroup(newEditorId());
        this.update({ ...this.workspace, groups: [...this.workspace.groups, right] });
        return right;
    }

    /** Restore only over a clean workspace; a preset must never discard drafts. */
    restore(value: unknown): boolean {
        if (this.closing || this.shuttingDown || this.workspace.groups.some(group => group.tabs.some(tab => tab.dirty))) return false;
        const workspace = restoreEditorWorkspace(value, this.registry);
        if (!workspace) return false;
        for (const id of this.sessions.keys()) this.disposeSession(id);
        this.update(workspace);
        return true;
    }

    /** Trusted resource-provider rename, retaining each instance and session. */
    renameResource(editorTypeId: string, from: string, to: string): boolean {
        const resolved = this.registry.resolve({ editorTypeId, resource: to });
        if (!resolved || this.closing || this.shuttingDown) return false;
        const groups = this.workspace.groups.map(group => ({ ...group, tabs: group.tabs.map(tab =>
            tab.editorTypeId === editorTypeId && tab.resource === from && tab.ownerId === resolved.registration.ownerId
                ? { ...tab, ...resolved.metadata, resource: to } : tab) }));
        this.closed = this.closed.map(entry => entry.editorTypeId === editorTypeId && entry.resource === from ? { ...entry, resource: to } : entry);
        this.update({ ...this.workspace, groups });
        return true;
    }

    /** Remove an already protected clean view synchronously (e.g. a shared text resource). */
    closeClean(id: string): boolean {
        const tab = this.tab(id);
        if (!tab || tab.dirty || this.closing || this.shuttingDown || this.sessions.get(id)?.operating) return false;
        this.removeClosed([tab]);
        return true;
    }

    async close(groupId: string, mode: CloseMode, id?: string): Promise<boolean> {
        const group = this.group(groupId);
        if (!group) return false;
        const index = group.tabs.findIndex((tab) => tab.id === id);
        if (mode !== "all" && index < 0) return false;

        const targets = {
            self: group.tabs.slice(index, index + 1),
            others: group.tabs.filter((tab) => tab.id !== id),
            right: group.tabs.slice(index + 1),
            all: group.tabs,
        }[mode].filter((tab) => mode === "self" || !tab.pinned);
        if (!targets.length) return false;

        return this.protectClose(targets, () => this.removeClosed(targets));
    }

    closeOwner(ownerId: string): Promise<boolean> {
        return this.closeMatching((tab) => tab.ownerId === ownerId);
    }

    closeMatching(matches: (tab: EditorTab) => boolean, afterClose?: () => void): Promise<boolean> {
        const tabs = this.workspace.groups.flatMap((group) => group.tabs.filter(matches));
        return this.protectClose(tabs, () => {
            if (tabs.length) this.removeClosed(tabs);
            afterClose?.();
        });
    }

    async retireResource(owner: string, input: EditorInput, fallback?: string): Promise<boolean> {
        const { editorTypeId, resource } = input;
        const registration = this.registry.get(editorTypeId);
        if (!resource || registration?.kind !== "resource" || registration.ownerId !== owner) return false;

        const matches = (entry: EditorInput) => entry.editorTypeId === editorTypeId && entry.resource === resource;
        const target = activeTab(this.focusedGroup);
        const active = target && matches(target);
        const tabs = this.workspace.groups.flatMap((group) => group.tabs.filter((tab) => tab.ownerId === owner && matches(tab)));
        const closed = await this.protectClose(tabs, () => {
            this.closed = this.closed.filter((entry) => !matches(entry));
            if (tabs.length) this.removeClosed(tabs, false);
        });
        if (closed && active && fallback && fallback !== resource) {
            this.open({ editorTypeId, resource: fallback });
        }
        return closed;
    }

    // Final view destruction is not a request to discard a draft. The native
    // close handshake must already have run for ordinary user-initiated quit.
    releaseOnUnmount(): void {
        if (this.unmounted) return;
        this.unmounted = true;
        this.shuttingDown = true;
        this.listeners.clear();
        this.endNavigation();
        for (const id of this.sessions.keys()) this.disposeSession(id);
    }

    requestShutdown(closeWindow: () => Promise<unknown>): Promise<boolean> {
        return this.protectClose(
            this.workspace.groups.flatMap((group) => group.tabs),
            async () => {
                this.shuttingDown = true;
                try {
                    await closeWindow();
                } catch (error) {
                    this.shuttingDown = this.unmounted;
                    throw error;
                }
                for (const id of this.sessions.keys()) this.disposeSession(id);
            }
        );
    }

    promote(id: string): void {
        if (this.closing || this.shuttingDown) return;
        this.changeTab(id, (tab) => (tab.preview ? { ...tab, preview: false } : tab));
    }

    context(id: string): EditorContext {
        if (this.unmounted) throw new Error("Editor manager is unmounted");
        const existing = this.sessions.get(id);
        if (existing) return existing.context;
        const tab = this.tab(id);
        const registration = tab && this.registry.get(tab.editorTypeId);
        if (!tab || !registration || registration.ownerId !== tab.ownerId) throw new Error("Editor is unavailable");

        const manager = this;
        const record: SessionRecord = {
            revision: 0,
            operating: false,
            context: {
                get viewState() { return manager.tab(id)?.viewState; },
                setViewState: value => {
                    const viewState = editorViewState(value);
                    if (value !== undefined && viewState === undefined || this.unmounted || this.shuttingDown) return false;
                    if (JSON.stringify(this.tab(id)?.viewState) !== JSON.stringify(viewState))
                        this.changeTab(id, tab => ({ ...tab, viewState }));
                    return true;
                },
                save: () => this.operate(id, "save"), discard: () => this.operate(id, "discard"),
            },
        };
        this.sessions.set(id, record);
        try {
            record.session = registration.createSession?.(tab, (dirty) => {
                if (this.sessions.get(id) !== record || this.shuttingDown) return;
                record.revision++;
                this.changeTab(id, (item) =>
                    item.dirty !== dirty || (dirty && item.preview)
                        ? { ...item, dirty, preview: item.preview && !dirty }
                        : item
                );
            });
            record.context.session = record.session;
            return record.context;
        } catch (error) {
            this.sessions.delete(id);
            throw error;
        }
    }

    pin(id: string, pinned: boolean): void {
        if (this.closing || this.shuttingDown) return;
        const group = this.findGroup(id);
        const tab = group?.tabs.find((item) => item.id === id);
        if (!group || !tab || tab.pinned === pinned) return;
        const tabs = group.tabs.filter((item) => item.id !== id);
        const boundary = tabs.filter((item) => item.pinned).length;
        tabs.splice(boundary, 0, { ...tab, pinned, preview: false });
        this.updateGroup({ ...group, tabs });
    }

    canStepTab(group: EditorGroup, id: string, direction: Direction): boolean {
        const index = group.tabs.findIndex((tab) => tab.id === id);
        return index >= 0 && group.tabs[index + direction]?.pinned === group.tabs[index].pinned;
    }

    stepTab(id: string, direction: Direction): void {
        const group = this.findGroup(id);
        if (!group || !this.canStepTab(group, id, direction)) return;
        const order = group.tabs.map((tab) => tab.id);
        const index = order.indexOf(id);
        order.splice(index, 1);
        order.splice(index + direction, 0, id);
        this.reorder(group.id, order);
    }

    reorder(groupId: string, order: readonly string[]): void {
        if (this.closing || this.shuttingDown) return;
        const group = this.group(groupId);
        if (!group || order.length !== group.tabs.length || new Set(order).size !== order.length) return;
        const byId = new Map(group.tabs.map((tab) => [tab.id, tab]));
        const tabs: EditorTab[] = [];
        for (const id of order) {
            const tab = byId.get(id);
            if (!tab) return;
            tabs.push(tab);
        }
        const sorted = pinnedFirst(tabs);
        if (sorted.some((tab, index) => tab !== group.tabs[index])) this.updateGroup({ ...group, tabs: sorted });
    }

    reopen(): EditorTab | undefined {
        if (this.closing || this.shuttingDown || !this.closed.length) return;
        const before = this.workspace;
        while (this.closed.length) {
            const previous = this.closed.shift()!;
            const tab = this.open(previous, {
                newInstance: true,
            });
            if (!tab) continue;
            if (previous.pinned) this.pin(tab.id, true);
            if (before === this.workspace) this.update({ ...this.workspace });
            return this.tab(tab.id);
        }
        this.update({ ...this.workspace });
    }

    private async protectClose(tabs: readonly EditorTab[], finish: () => void | Promise<void>): Promise<boolean> {
        if (this.closing || this.shuttingDown || tabs.some(({ id }) => this.sessions.get(id)?.operating)) return false;

        const revisions = tabs.map(({ id }) => this.sessions.get(id)?.revision ?? 0);
        const unchanged = () =>
            !this.unmounted &&
            tabs.every(({ id }, index) => (this.sessions.get(id)?.revision ?? 0) === revisions[index]);
        this.closing = true;
        try {
            const saves: string[] = [];
            const discards: string[] = [];
            for (const tab of tabs) {
                if (!tab.dirty) continue;
                const session = this.sessions.get(tab.id)?.session;
                const decision = await this.feedback?.confirm({ tab, canSave: !!session?.save });
                if (!decision || decision === "cancel" || !unchanged()) return false;
                if (decision === "save") saves.push(tab.id);
                else if (session?.discard) discards.push(tab.id);
            }
            for (const id of saves) {
                if (!(await this.perform(id, "save")) || !unchanged()) return false;
            }
            for (const id of discards) {
                if (!(await this.perform(id, "discard")) || !unchanged()) return false;
            }
            if (this.unmounted) return false;
            await finish();
            return true;
        } finally {
            this.closing = false;
        }
    }

    private async operate(id: string, operation: EditorOperation): Promise<boolean> {
        if (this.closing || this.shuttingDown) return false;
        return this.perform(id, operation);
    }

    private async perform(id: string, operation: EditorOperation): Promise<boolean> {
        const tab = this.tab(id);
        const record = this.sessions.get(id);
        const session = record?.session;
        if (!tab?.dirty || !record || !session || record.operating) return false;

        const revision = record.revision;
        record.operating = true;
        try {
            const result = await session[operation]?.();
            if (result === true && record.revision === revision) {
                this.changeTab(id, (item) => ({ ...item, dirty: false }));
                return true;
            }
        } catch {
            // A provider failure leaves the editor open with its draft.
        } finally {
            record.operating = false;
        }
        this.feedback?.failed(tab, operation);
        return false;
    }

    private removeClosed(tabs: readonly EditorTab[], remember = true): void {
        const removed = new Set(tabs.map((tab) => tab.id));
        const groups = this.workspace.groups.map((group) => {
            const targets = group.tabs.filter((tab) => removed.has(tab.id));
            if (remember && targets.length) this.rememberClosed(targets, group);
            return removeTabs(group, removed);
        });
        for (const id of removed) this.disposeSession(id);
        this.updateAfterRemoval(groups);
    }

    // Keep an explicitly opened empty split until the user closes it or adds a tab.
    // Only collapse groups that became empty as a result of this operation.
    private updateAfterRemoval(groups: readonly EditorGroup[], focusedGroupId = this.workspace.focusedGroupId): void {
        const remaining = groups.filter((group) => group.tabs.length || !this.group(group.id)?.tabs.length);
        const retained = remaining.length
            ? remaining
            : [groups.find((group) => group.id === focusedGroupId) ?? groups[0]];
        const focus = retained.find((group) => group.id === focusedGroupId) ?? retained[0];
        this.update({ ...this.workspace, groups: retained, focusedGroupId: focus.id });
    }

    private disposeSession(id: string): void {
        const record = this.sessions.get(id);
        this.sessions.delete(id);
        try {
            record?.session?.dispose?.();
        } catch (error) {
            console.error("Could not dispose editor session", error);
        }
    }

    private tab(id: string): EditorTab | undefined {
        return this.findGroup(id)?.tabs.find((tab) => tab.id === id);
    }

    private changeTab(id: string, change: (tab: EditorTab) => EditorTab): void {
        const group = this.findGroup(id);
        const tab = group?.tabs.find((item) => item.id === id);
        if (!group || !tab) return;

        const updated = change(tab);
        if (updated !== tab)
            this.updateGroup({ ...group, tabs: group.tabs.map((item) => (item === tab ? updated : item)) });
    }

    private rememberClosed(tabs: readonly EditorTab[], group: EditorGroup): void {
        const recent = [...tabs].reverse();
        const active = activeTab(group);
        if (active && recent.includes(active)) recent.unshift(...recent.splice(recent.indexOf(active), 1));
        const entries = recent.map(({ editorTypeId, resource, pinned }) => ({ editorTypeId, resource, pinned }));
        this.closed = [...entries, ...this.closed].slice(0, historyLimit);
    }

    private group(id: string): EditorGroup | undefined {
        return this.workspace.groups.find((group) => group.id === id);
    }

    private findGroup(tabId: string): EditorGroup | undefined {
        return this.workspace.groups.find((group) => group.tabs.some((tab) => tab.id === tabId));
    }

    private updateGroup(group: EditorGroup, focusedGroupId = this.workspace.focusedGroupId): void {
        this.update({
            ...this.workspace,
            groups: this.workspace.groups.map((item) => (item.id === group.id ? group : item)),
            focusedGroupId,
        });
    }

    private update(workspace: EditorWorkspace): void {
        if (workspace.layout) workspace = { ...workspace, layout: editorTopology(workspace.groups, workspace.layout) };
        if (
            workspace.maximizedGroupId &&
            (workspace.groups.length < 2 || workspace.maximizedGroupId !== workspace.focusedGroupId)
        ) {
            workspace = { ...workspace };
            delete workspace.maximizedGroupId;
        }
        const previous = this.workspace;
        const previousActive = this.focusedGroup.activeId;
        this.workspace = workspace;
        const activeId = this.focusedGroup.activeId;
        if (!this.navigating) this.endNavigation();
        if (previous.groups !== workspace.groups) {
            const live = new Set(workspace.groups.flatMap((group) => group.tabs.map((tab) => tab.id)));
            this.recentTabs = this.recentTabs.filter((id) => live.has(id));
        }
        if (activeId && (activeId !== previousActive || previous.focusedGroupId !== workspace.focusedGroupId)) {
            this.recentTabs = [activeId, ...this.recentTabs.filter((id) => id !== activeId)];
        }
        for (const listener of this.listeners) listener(workspace);
    }
}

import type { Events } from '../core/events';
import type { Document } from '../workspace/documents';
import { Group } from './group.svelte';

export interface EditorTarget {
    group: Group;
    line: number;
    column: number;
}

/** Owns editor group topology and selection, without depending on Monaco or WorkbenchState. */
export class EditorState {
    groups = $state([new Group()]);
    current = $state(this.groups[0]);
    target = $state.raw<EditorTarget>();

    constructor(private readonly events: Events, private readonly reveal: () => void = () => {}) {}

    focus(group: Group) {
        if (!this.groups.includes(group)) return false;
        this.current = group;
        return true;
    }

    open(file: Document, group = this.current) {
        if (!this.focus(group)) return false;
        const isNew = !group.tabs.includes(file);
        this.reveal();
        group.open(file);
        if (isNew) this.events.emit('open', file, group);
        this.events.emit('select', file, group);
        return true;
    }

    jump(file: Document, line: number, column = 1) {
        if (this.open(file)) this.target = { group: this.current, line, column };
    }

    private insertAfter(source: Group) {
        const index = this.groups.indexOf(source);
        if (index < 0) throw Error('Unknown editor group');
        const group = new Group();
        this.groups.splice(index + 1, 0, group);
        return group;
    }

    clone(source = this.current) {
        const group = this.insertAfter(source);
        group.tabs = [...source.tabs];
        group.actions = source.actions;
        group.menus = source.menus;
        if (source.active) this.open(source.active, group);
        return group;
    }

    split(file = this.current.active) {
        if (!file) return;
        const group = this.insertAfter(this.current);
        this.open(file, group);
    }

    private removeEmpty(group: Group) {
        const index = this.groups.indexOf(group);
        if (index < 0 || group.tabs.length || this.groups.length === 1) return;
        this.groups.splice(index, 1);
        if (this.current === group) this.current = this.groups[0];
        if (this.target?.group === group) this.target = undefined;
    }

    move(file: Document, source: Group | undefined, dest: Group, index: number) {
        if (!this.groups.includes(dest) || (source && !this.groups.includes(source))) return false;
        if (source && !source.tabs.includes(file)) return false;
        const old = dest.tabs.indexOf(file);
        if (old >= 0) dest.tabs.splice(old, 1);
        const position = Math.max(0, Math.min(Number.isFinite(index) ? Math.trunc(index) : dest.tabs.length, dest.tabs.length));
        dest.tabs.splice(position, 0, file);
        this.open(file, dest);
        if (source && source !== dest) {
            source.remove(file);
            this.removeEmpty(source);
        }
        this.events.emit('move', file, source ?? dest, dest, position);
        return true;
    }

    detach(file: Document, group = this.current) {
        if (!this.groups.includes(group) || !group.tabs.includes(file)) return false;
        const active = this.current.active;
        group.remove(file);
        this.events.emit('close', file, group);
        this.removeEmpty(group);
        if (this.current.active && this.current.active !== active)
            this.events.emit('select', this.current.active, this.current);
        return true;
    }
}

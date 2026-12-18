import type { Command } from '../extensions/contributions.svelte';
import type { WorkbenchState } from '../workbench/state.svelte';

export interface ActionDescriptor {
    id: string;
    title: string;
    f1?: boolean;
    shortcut?: string;
    menu?: Command['menu'];
}

export abstract class Action2 {
    readonly desc: ActionDescriptor;
    constructor(desc: ActionDescriptor) { this.desc = desc; }
    abstract run(bench: WorkbenchState, ...args: unknown[]): unknown;
}
export type ActionConstructor = new () => Action2;

export function toCommand(input: Command | Action2 | ActionConstructor): Command {
    const action = typeof input === 'function' ? new input() : input;
    if (!(action instanceof Action2)) return action;
    const { f1, menu, ...desc } = action.desc;
    return {
        ...desc,
        menu: menu ?? (f1 === false ? false : undefined),
        run: (bench, ...args) => action.run(bench, ...args),
    };
}

export function registerAction2(bench: WorkbenchState, ctor: ActionConstructor) {
    return bench.api.extension.registerAction(toCommand(ctor));
}

export enum KeybindingWeight {
    EditorCore = 0,
    EditorContrib = 100,
    WorkbenchContrib = 200,
    BuiltinExtension = 300,
    ExternalExtension = 400,
}

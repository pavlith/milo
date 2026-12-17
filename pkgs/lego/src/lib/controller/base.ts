import type { WorkbenchState } from '../workbench/state.svelte';
export abstract class Controller {
    constructor(protected readonly bench: WorkbenchState) {}
}

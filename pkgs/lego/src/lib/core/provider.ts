import { mount, unmount } from 'svelte';
import Workbench from '../workbench/Workbench.svelte';
import { WorkbenchState } from '../workbench/state.svelte';
import { type Workspace } from '../workspace/documents';
import type { WorkbenchAPI } from './api';

export type Config = Partial<Workspace>;
export class WorkbenchRuntime {
    readonly bench: WorkbenchState;
    readonly api: WorkbenchAPI;
    /** @deprecated Use api. */
    get molecule() {
        return this.api;
    }
    private cleanup?: () => Promise<void>;
    private disposed = false;
    private disposing?: Promise<void>;
    private mounting = false;
    private beforeInit = new Set<(api: WorkbenchAPI) => void>();
    private beforeLoad = new Set<(api: WorkbenchAPI) => void>();
    constructor(config: Config = {}) {
        this.bench = new WorkbenchState({
            ...config,
            name: config.name ?? 'IDE',
            files: config.files ?? [],
            beforeLoad: (api) => {
                config.beforeLoad?.(api);
                for (const listener of this.beforeLoad) listener(api);
                this.beforeLoad.clear();
            },
        });
        this.api = this.bench.api;
    }
    getConfig() {
        return { ...this.bench.workspace };
    }
    onBeforeInit(listener: (api: WorkbenchAPI) => void) {
        this.beforeInit.add(listener);
        return () => this.beforeInit.delete(listener);
    }
    onBeforeLoad(listener: (api: WorkbenchAPI) => void) {
        this.beforeLoad.add(listener);
        return () => this.beforeLoad.delete(listener);
    }
    render(target: HTMLElement) {
        if (this.disposed || this.bench.lifetime.disposed || this.cleanup || this.mounting)
            throw Error('This instance has already been mounted or disposed');
        this.mounting = true;
        try {
            for (const listener of this.beforeInit) listener(this.api);
            this.beforeInit.clear();
            if (this.disposed) throw Error('This instance was disposed during initialization');
            const app = mount(Workbench, { target, props: { bench: this.bench } });
            this.cleanup = () => unmount(app);
            return this;
        } finally {
            this.mounting = false;
        }
    }
    dispose() {
        if (this.disposing) return this.disposing;
        this.disposed = true;
        this.beforeInit.clear();
        this.beforeLoad.clear();
        this.disposing = Promise.resolve().then(async () => {
            try {
                await this.cleanup?.();
            } finally {
                this.bench.disposeRegistrations();
            }
        });
        return this.disposing;
    }
}

export function createWorkbench(config?: Config): WorkbenchRuntime;
export function createWorkbench(target: HTMLElement, workspace: Workspace): WorkbenchRuntime;
export function createWorkbench(targetOrConfig: HTMLElement | Config = {}, workspace?: Workspace) {
    if (typeof HTMLElement !== 'undefined' && targetOrConfig instanceof HTMLElement)
        return new WorkbenchRuntime(workspace).render(targetOrConfig);
    return new WorkbenchRuntime(targetOrConfig as Config);
}

/** @deprecated Use WorkbenchRuntime. */
export { WorkbenchRuntime as Instance };
/** @deprecated Use createWorkbench. */
export const create = createWorkbench;

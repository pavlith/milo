import { mount, unmount } from 'svelte';
import Workbench from '../workbench/Workbench.svelte';
import { WorkbenchState } from '../workbench/state.svelte';
import { type Workspace } from '../workspace/documents';
import type { Molecule } from './api';

export type Config = Partial<Workspace>;
export class Instance {
    readonly bench: WorkbenchState;
    readonly molecule: Molecule;
    private cleanup?: () => Promise<void>;
    private disposed = false;
    private disposing?: Promise<void>;
    private mounting = false;
    private beforeInit = new Set<(api: Molecule) => void>();
    private beforeLoad = new Set<(api: Molecule) => void>();
    constructor(config: Config = {}) {
        this.bench = new WorkbenchState({
            ...config,
            name: config.name ?? 'Lego IDE',
            files: config.files ?? [],
            beforeLoad: (api) => {
                config.beforeLoad?.(api);
                for (const listener of this.beforeLoad) listener(api);
                this.beforeLoad.clear();
            },
        });
        this.molecule = this.bench.molecule;
    }
    getConfig() {
        return { ...this.bench.workspace };
    }
    onBeforeInit(listener: (api: Molecule) => void) {
        this.beforeInit.add(listener);
        return () => this.beforeInit.delete(listener);
    }
    onBeforeLoad(listener: (api: Molecule) => void) {
        this.beforeLoad.add(listener);
        return () => this.beforeLoad.delete(listener);
    }
    render(target: HTMLElement) {
        if (this.disposed || this.cleanup || this.mounting)
            throw Error('This instance has already been mounted or disposed');
        this.mounting = true;
        try {
            for (const listener of this.beforeInit) listener(this.molecule);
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
                this.bench.dialogs.dispose();
                this.bench.extensions.dispose();
                this.bench.events.clear();
            }
        });
        return this.disposing;
    }
}

export function create(config?: Config): Instance;
export function create(target: HTMLElement, workspace: Workspace): Instance;
export function create(targetOrConfig: HTMLElement | Config = {}, workspace?: Workspace) {
    if (typeof HTMLElement !== 'undefined' && targetOrConfig instanceof HTMLElement)
        return new Instance(workspace).render(targetOrConfig);
    return new Instance(targetOrConfig as Config);
}

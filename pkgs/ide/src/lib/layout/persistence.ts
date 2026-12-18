import { findLayoutNode, parseLayoutSnapshot, type LayoutSnapshot, type LayoutDirection } from './model';

export interface WorkbenchLayoutSnapshot {
    version: 1;
    shell: LayoutSnapshot;
    primaryView: string;
    secondaryView: string;
    panelView: string;
    editorDirection: LayoutDirection;
    panelMaximized: boolean;
    editor?: unknown;
}
export interface LayoutStorage {
    initial?: unknown;
    /** Resolve after atomic replacement; rejection must preserve the previous durable snapshot. */
    save?: (snapshot: WorkbenchLayoutSnapshot, signal: AbortSignal) => void | Promise<void>;
}
/** Reconcile the current shell schema, rather than accepting arbitrary/unknown region trees. */
export function parseWorkbenchLayout(value: unknown): WorkbenchLayoutSnapshot | null {
    if (!value || typeof value !== 'object') return null;
    const input = value as Record<string, unknown>;
    const shell = parseLayoutSnapshot(input.shell);
    if (
        input.version !== 1 ||
        !shell ||
        shell.root.kind !== 'split' ||
        shell.root.id !== 'workbench' ||
        shell.root.direction !== 'horizontal' ||
        shell.root.hidden ||
        shell.root.size.unit === 'collapsed'
    )
        return null;
    const rootIds = shell.root.children
        .map((child) => child.id)
        .sort()
        .join(',');
    if (rootIds !== 'main,primary-sidebar,secondary-sidebar') return null;
    const main = findLayoutNode(shell.root, 'main');
    if (
        main?.kind !== 'split' ||
        main.direction !== 'vertical' ||
        main.hidden ||
        main.size.unit === 'collapsed' ||
        main.children.map((child) => child.id).join(',') !== 'editor,bottom-panel'
    )
        return null;
    for (const id of ['primary-sidebar', 'secondary-sidebar', 'editor', 'bottom-panel'])
        if (findLayoutNode(shell.root, id)?.kind !== 'region') return null;
    const editor = findLayoutNode(shell.root, 'editor')!;
    if (editor.hidden || editor.size.unit === 'collapsed') return null;
    const validView = (id: unknown): id is string =>
        typeof id === 'string' && !!id.trim() && id.length <= 200 && !/[\u0000-\u001f]/.test(id);
    if (
        !validView(input.primaryView) ||
        !validView(input.secondaryView) ||
        !validView(input.panelView) ||
        !['horizontal', 'vertical'].includes(String(input.editorDirection)) ||
        typeof input.panelMaximized !== 'boolean'
    )
        return null;
    const panel = findLayoutNode(shell.root, 'bottom-panel')!;
    if (input.panelMaximized && (panel.hidden || panel.size.unit === 'collapsed')) return null;
    return {
        version: 1,
        editor: input.editor,
        shell,
        primaryView: input.primaryView,
        secondaryView: input.secondaryView,
        panelView: input.panelView,
        editorDirection: input.editorDirection as LayoutDirection,
        panelMaximized: input.panelMaximized,
    };
}

type Pending = { snapshot: WorkbenchLayoutSnapshot; encoded: string };
/** Debounced, serialized and coalesced writes. Failed writes remain available for explicit retry. */
export class LayoutPersistence {
    private readonly controller = new AbortController();
    private timer?: ReturnType<typeof setTimeout>;
    private pending?: Pending;
    private writing?: Pending;
    private running?: Promise<boolean>;
    private saved: string;
    constructor(
        private storage: LayoutStorage | undefined,
        initial: WorkbenchLayoutSnapshot,
        private onError: (error: unknown) => void
    ) {
        this.saved = JSON.stringify(initial);
    }
    get available() {
        return !!this.storage?.save;
    }
    request(snapshot: WorkbenchLayoutSnapshot): boolean {
        if (this.controller.signal.aborted) return false;
        const valid = parseWorkbenchLayout(snapshot);
        if (!valid) {
            this.onError(Error('Invalid layout snapshot'));
            return false;
        }
        if (!this.storage?.save) return true;
        const encoded = JSON.stringify(valid);
        if (this.writing?.encoded === encoded || (!this.writing && encoded === this.saved)) {
            this.pending = undefined;
            return true;
        }
        this.pending = { snapshot: valid, encoded };
        clearTimeout(this.timer);
        this.timer = setTimeout(() => {
            this.timer = undefined;
            void this.flush();
        }, 150);
        return true;
    }
    async flush(): Promise<boolean> {
        clearTimeout(this.timer);
        this.timer = undefined;
        if (this.running) {
            const result = await this.running;
            return result && this.pending ? this.flush() : result;
        }
        this.running = this.drain().finally(() => {
            this.running = undefined;
        });
        return this.running;
    }
    private async drain(): Promise<boolean> {
        while (this.pending && !this.controller.signal.aborted) {
            const current = this.pending;
            this.pending = undefined;
            this.writing = current;
            try {
                await this.storage?.save?.(structuredClone(current.snapshot), this.controller.signal);
                if (this.controller.signal.aborted) return false;
                this.saved = current.encoded;
            } catch (error) {
                if (!this.controller.signal.aborted) {
                    this.pending ??= current;
                    this.onError(error);
                }
                return false;
            } finally {
                this.writing = undefined;
            }
        }
        return !this.controller.signal.aborted;
    }
    dispose() {
        clearTimeout(this.timer);
        this.pending = undefined;
        this.controller.abort();
    }
}

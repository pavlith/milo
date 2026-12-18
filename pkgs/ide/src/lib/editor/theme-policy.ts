import type { editor } from 'monaco-editor';

/** Monaco has one theme per module/page. Last focused participant owns it. */
export class MonacoThemePolicy {
    private sequence = 0;
    private readonly freeNames: string[] = [];
    private active?: symbol;
    private clock = 0;
    private readonly entries = new Map<
        symbol,
        { name: string; data?: editor.IStandaloneThemeData; touched: number }
    >();
    private readonly apply: (name: string, data: editor.IStandaloneThemeData) => void;
    constructor(apply: (name: string, data: editor.IStandaloneThemeData) => void) { this.apply = apply; }
    refresh() {
        const entry = this.active && this.entries.get(this.active);
        if (entry?.data) this.apply(entry.name, entry.data);
    }
    register() {
        const token = Symbol();
        const entry: { name: string; data?: editor.IStandaloneThemeData; touched: number } = {
            name: this.freeNames.pop() ?? 'pavlith-ide-' + ++this.sequence,
            touched: 0,
        };
        this.entries.set(token, entry);
        const publish = () => {
            if (entry.data) this.apply(entry.name, entry.data);
        };
        return {
            update: (data: editor.IStandaloneThemeData) => {
                if (!this.entries.has(token)) return;
                entry.data = data;
                if (!this.active) {
                    this.active = token;
                    entry.touched = ++this.clock;
                }
                if (this.active === token) publish();
            },
            activate: () => {
                if (!this.entries.has(token)) return;
                const changed = this.active !== token;
                this.active = token;
                entry.touched = ++this.clock;
                if (changed) publish();
            },
            dispose: () => {
                if (!this.entries.delete(token)) return;
                this.freeNames.push(entry.name);
                if (this.active !== token) return;
                const next = [...this.entries]
                    .filter(([, candidate]) => candidate.data)
                    .sort((a, b) => b[1].touched - a[1].touched)[0];
                this.active = next?.[0];
                if (next?.[1].data) this.apply(next[1].name, next[1].data);
            },
        };
    }
}

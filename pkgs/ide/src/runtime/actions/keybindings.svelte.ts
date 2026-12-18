import { SvelteMap } from 'svelte/reactivity';
export interface KeybindingCommand { id: string; shortcut?: string; }

export interface KeyStroke {
    ctrlKey: boolean;
    shiftKey: boolean;
    altKey: boolean;
    metaKey: boolean;
    key: string;
}
function parse(part: string): KeyStroke {
    const keys = part.toUpperCase().split('+');
    const key = keys.pop() ?? '';
    return {
        ctrlKey: keys.includes('CTRL'),
        shiftKey: keys.includes('SHIFT'),
        altKey: keys.includes('ALT'),
        metaKey: keys.includes('META'),
        key,
    };
}
export class Keybindings<T extends KeybindingCommand> {
    private overrides = new SvelteMap<string, string>();
    private prefix = '';
    private expires = 0;
    private readonly items: () => T[];
    constructor(items: () => T[]) { this.items = items; }
    set(id: string, shortcut: string) {
        this.overrides.set(id, shortcut);
    }
    reset(id?: string) {
        if (id) this.overrides.delete(id);
        else this.overrides.clear();
        this.prefix = '';
    }
    shortcut(item: T) {
        return this.overrides.get(item.id) ?? item.shortcut ?? '';
    }
    queryGlobalKeybinding(id: string) {
        const item = this.items().find((item) => item.id === id);
        const text = item && this.shortcut(item);
        return text ? text.trim().split(/\s+/).map(parse) : null;
    }
    convertSimpleKeybindingToString(strokes: KeyStroke[] | null = []) {
        const mac = typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform);
        return (
            strokes
                ?.map((s) =>
                    [
                        s.ctrlKey && (mac ? '⌘' : 'Ctrl'),
                        s.metaKey && 'Meta',
                        s.altKey && (mac ? '⌥' : 'Alt'),
                        s.shiftKey && (mac ? '⇧' : 'Shift'),
                        s.key,
                    ]
                        .filter(Boolean)
                        .join(mac ? '' : '+')
                )
                .join(' ') ?? ''
        );
    }
    match(event: KeyboardEvent) {
        if (
            event.defaultPrevented ||
            event.isComposing ||
            ['Shift', 'Control', 'Meta', 'Alt'].includes(event.key)
        )
            return;
        const key = event.code.startsWith('Key') ? event.code.slice(3) : event.key.toUpperCase();
        const stroke = [
            event.ctrlKey || event.metaKey ? 'CTRL' : '',
            event.altKey ? 'ALT' : '',
            event.shiftKey ? 'SHIFT' : '',
            key,
        ]
            .filter(Boolean)
            .join('+');
        const previous = Date.now() < this.expires ? this.prefix : '';
        this.prefix = '';
        const commands = this.items();
        for (const candidate of previous ? [previous + ' ' + stroke, stroke] : [stroke]) {
            const match = commands.find((item) => this.shortcut(item).toUpperCase() === candidate);
            if (match) return match;
            if (
                commands.some((item) =>
                    this.shortcut(item)
                        .toUpperCase()
                        .startsWith(candidate + ' ')
                )
            ) {
                this.prefix = candidate;
                this.expires = Date.now() + 1500;
                event.preventDefault();
                event.stopPropagation();
                return;
            }
        }
    }
}

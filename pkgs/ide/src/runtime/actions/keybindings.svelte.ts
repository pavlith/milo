import { ShortcutResolver } from './shortcuts.ts';
import { SvelteMap } from 'svelte/reactivity';
export interface KeybindingCommand {
    id: string;
    shortcut?: string;
}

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
    private readonly resolver = new ShortcutResolver();
    private readonly items: () => T[];
    private readonly changed?: (id?: string, shortcut?: string) => void;
    constructor(items: () => T[], changed?: (id?: string, shortcut?: string) => void) {
        this.items = items; this.changed = changed;
    }
    set(id: string, shortcut: string) {
        this.overrides.set(id, shortcut);
        this.changed?.(id, shortcut);
    }
    reset(id?: string) {
        if (id) this.overrides.delete(id);
        else this.overrides.clear();
        this.resolver.reset();
        this.changed?.(id);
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
        return this.resolver.resolve(
            event,
            this.items().map((item, index) => ({
                value: item,
                shortcut: this.shortcut(item),
                priority: -index,
            })),
            typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform),
            true
        );
    }
}

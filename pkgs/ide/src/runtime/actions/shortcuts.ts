import { SvelteMap } from 'svelte/reactivity';
import { editableControl } from './context.ts';
import type { ActionContext, ActionRegistry, Binding } from './registry.ts';

const isMac = () => /Macintosh|Mac OS/.test(navigator.userAgent);

export function formatShortcut({ key, shift, alt, noPrimary, chord }: Binding, mac = isMac()): string {
    const label = key.toLowerCase() === 'tab' ? 'Tab' : key.toUpperCase();
    const first = mac
        ? `${noPrimary ? '' : '⌘'}${alt ? '⌥' : ''}${shift ? '⇧' : ''}${label}`
        : `${noPrimary ? '' : 'Ctrl+'}${alt ? 'Alt+' : ''}${shift ? 'Shift+' : ''}${label}`;
    return (
        first +
        (chord
            ? ' ' +
              chord
                  .split(/\s+/)
                  .map((stroke) => {
                      const binding = parseShortcut(stroke);
                      return binding ? formatShortcut(binding, mac) : stroke;
                  })
                  .join(' ')
            : '')
    );
}

/** Project text-host bindings into the same registered Binding contract. */
export function parseShortcut(shortcut?: string): Binding | undefined {
    if (!shortcut?.trim()) return;
    const [first, ...chord] = shortcut.trim().split(/\s+/);
    const parts = first.split('+');
    const key = parts.pop();
    if (!key) return;
    const modifiers = parts.map((part) => part.toLowerCase());
    if (modifiers.some((part) => !['ctrl', 'meta', 'alt', 'shift'].includes(part))) return;
    return {
        key,
        noPrimary: !modifiers.includes('ctrl') && !modifiers.includes('meta'),
        alt: modifiers.includes('alt'),
        shift: modifiers.includes('shift'),
        editable: true,
        ...(chord.length ? { chord: chord.join(' ') } : {}),
    };
}

export interface ShortcutCandidate<T> {
    value: T;
    shortcut: string;
    priority?: number;
}

/** One resolver for chords, text bindings and registered actions. State belongs to its owner. */
export class ShortcutResolver {
    private prefix = '';
    private expires = 0;
    private overrides = new SvelteMap<string, string>();
    set(id: string, shortcut: string) {
        this.overrides.set(id, shortcut);
        this.resetChord();
    }
    get(id: string, fallback: string) {
        return this.overrides.get(id) ?? fallback;
    }
    reset(id?: string) {
        if (id) this.overrides.delete(id);
        else this.overrides.clear();
        this.resetChord();
    }
    private resetChord() {
        this.prefix = '';
        this.expires = 0;
    }
    resolve<T>(
        event: KeyboardEvent,
        candidates: readonly ShortcutCandidate<T>[],
        mac = false,
        physical = false
    ): T | undefined {
        if (
            event.defaultPrevented ||
            event.isComposing ||
            event.keyCode === 229 ||
            event.repeat ||
            ['Shift', 'Control', 'Meta', 'Alt'].includes(event.key)
        )
            return;
        if (mac ? event.ctrlKey : event.metaKey) return;
        const key =
            physical && event.code?.startsWith('Key') ? event.code.slice(3) : event.key.toUpperCase();
        const stroke = [
            mac ? event.metaKey && 'CTRL' : event.ctrlKey && 'CTRL',
            event.altKey && 'ALT',
            event.shiftKey && 'SHIFT',
            key,
        ]
            .filter(Boolean)
            .join('+');
        const previous = Date.now() < this.expires ? this.prefix : '';
        this.resetChord();
        for (const candidate of previous ? [previous + ' ' + stroke, stroke] : [stroke]) {
            let best: T | undefined;
            let score = -Infinity;
            let chord = false;
            for (const item of candidates) {
                const binding = item.shortcut.trim().toUpperCase().replace(/\s+/g, ' ');
                if (binding.startsWith(candidate + ' ')) chord = true;
                if (binding !== candidate) continue;
                const rank = item.priority ?? 0;
                if (rank > score) {
                    best = item.value;
                    score = rank;
                } else if (rank === score) best = undefined;
            }
            if (best !== undefined) return best;
            if (chord) {
                this.prefix = candidate;
                this.expires = Date.now() + 1500;
                event.preventDefault();
                event.stopPropagation();
                return;
            }
        }
    }
}

export function resolveShortcut(
    actions: ActionRegistry,
    event: KeyboardEvent,
    context: ActionContext,
    mac: boolean,
    editable: boolean
) {
    const candidates = actions.list().flatMap(({ id, binding }) => {
        if (!binding || (editable && !binding.editable)) return [];
        if (context.layer !== 'workbench' && binding.context !== context.layer) return [];
        if (binding.context && !context.flags.includes(binding.context)) return [];
        if (actions.status({ id }, '', context) !== 'enabled') return [];
        const base = formatShortcut(binding, false);
        const shortcut = actions.shortcuts.get(id, base);
        const keyMatch = event.key.toLowerCase() === binding.key.toLowerCase();
        // Physical codes cover non-Latin layouts; use the same normalized stroke resolver.
        const normalized = event.key;
        let text = shortcut;
        if (binding.code && event.code === binding.code && !keyMatch) {
            const strokes = shortcut.toUpperCase().split(/\s+/);
            const parts = strokes[0].split('+');
            parts[parts.length - 1] = normalized.toUpperCase();
            strokes[0] = parts.join('+');
            text = strokes.join(' ');
        }
        return [
            {
                value: id,
                shortcut: text,
                priority:
                    (binding.priority ?? 0) +
                    (binding.context && binding.context !== 'workbench' ? 2 : 0) +
                    Number(keyMatch),
            },
        ];
    });
    return actions.shortcuts.resolve(event, candidates, mac);
}

export function bindShortcuts(
    actions: ActionRegistry,
    target: Pick<Window, 'addEventListener' | 'removeEventListener'> = window,
    mac = isMac(),
    isEditable = editableControl,
    ownsEvent: (event: KeyboardEvent) => boolean = () => true
) {
    const onKeydown = (event: KeyboardEvent) => {
        if (!ownsEvent(event)) return;
        const context = actions.context();
        const editable = isEditable(event.composedPath()[0] ?? event.target);
        const flags =
            editable === context.flags.includes('editable')
                ? context.flags
                : editable
                  ? [...context.flags, 'editable' as const]
                  : context.flags.filter((flag) => flag !== 'editable');
        const id = resolveShortcut(actions, event, { ...context, flags }, mac, editable);
        if (!id) return;
        event.preventDefault();
        void actions.invoke({ id });
    };
    target.addEventListener('keydown', onKeydown);
    return () => target.removeEventListener('keydown', onKeydown);
}

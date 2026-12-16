import type { ResourcePickerSelection } from "./types.ts";

export function uniqueProviderKeys<K extends string>(keys: readonly K[]): K[] {
    return [...new Set(keys.filter(Boolean))];
}

export function selectionKey(value: ResourcePickerSelection): string {
    return JSON.stringify([value.provider, value.item.id]);
}

export function toggleResourceSelection<K extends string>(
    selected: readonly ResourcePickerSelection<K>[], value: ResourcePickerSelection<K>, limit: number
): ResourcePickerSelection<K>[] {
    const key = selectionKey(value);
    if (selected.some(item => selectionKey(item) === key)) return selected.filter(item => selectionKey(item) !== key);
    return selected.length < limit ? [...selected, value] : [...selected];
}

export function uniqueResourceItems<T extends { id: string }>(items: readonly T[]): T[] {
    return [...new Map(items.filter(item => item.id).map(item => [item.id, item])).values()];
}

/** Toggle a stable key without mutating the existing ordered selection. */
export function toggleSelection<K extends string | number>(selected: K[], key: K, limit: number): K[] {
    if (selected.includes(key)) return selected.filter(item => item !== key);
    return selected.length < limit ? [...selected, key] : selected;
}

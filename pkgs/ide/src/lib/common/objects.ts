export function flatObject(value: object) {
    const out: Record<string, unknown> = Object.create(null);
    function visit(object: object, prefix: string) {
        for (const [key, item] of Object.entries(object)) {
            const path = prefix + key;
            if (item && typeof item === 'object' && !Array.isArray(item) && Object.keys(item).length)
                visit(item, path + '.');
            else out[path] = item;
        }
    }
    visit(value, '');
    return out;
}
export function normalizeFlatObject<T = Record<string, unknown>>(json: string): T {
    const values = JSON.parse(json);
    if (!values || Array.isArray(values) || typeof values !== 'object')
        throw Error('Settings must be a JSON object');
    const result: Record<string, unknown> = Object.create(null);
    for (const [path, value] of Object.entries(values)) {
        const keys = path.split('.');
        let target = result;
        for (const key of keys.slice(0, -1)) {
            const next = (target[key] ??= Object.create(null));
            if (!next || typeof next !== 'object' || Array.isArray(next))
                throw Error('Conflicting setting ' + path);
            target = next as Record<string, unknown>;
        }
        target[keys.at(-1)!] = value;
    }
    return result as T;
}

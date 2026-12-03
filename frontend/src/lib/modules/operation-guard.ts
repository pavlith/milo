// Take all keys synchronously before sending a request. Disjoint operations can run together.
export async function runGuarded<T>(pending: Set<string>, keys: readonly string[], run: () => PromiseLike<T>) {
    if (keys.some((key) => pending.has(key))) return;
    for (const key of keys) pending.add(key);
    try {
        return await run();
    } finally {
        for (const key of keys) pending.delete(key);
    }
}

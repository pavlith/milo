type Change = (target: object, property: PropertyKey, value: unknown) => void;
export interface IObservable {
    subscribe: (listener: Change) => () => void;
}
export function observableWrapper<T extends object>(object: T, callback?: Change): T & IObservable {
    const listeners = new Set<Change>();
    const cache = new WeakMap<object, object>();
    const subscribe = (listener: Change) => {
        listeners.add(listener);
        return () => {
            listeners.delete(listener);
        };
    };
    function wrap(target: object): object {
        const existing = cache.get(target);
        if (existing) return existing;
        const proxy = new Proxy(target, {
            get(target, key, receiver) {
                if (target === object && key === 'subscribe') return subscribe;
                const value = Reflect.get(target, key, receiver);
                if (
                    value &&
                    typeof value === 'object' &&
                    (Array.isArray(value) || Object.getPrototypeOf(value) === Object.prototype)
                )
                    return wrap(value);
                return value;
            },
            set(target, key, value, receiver) {
                if (!Reflect.set(target, key, value, receiver)) return false;
                callback?.(target, key, value);
                listeners.forEach((fn) => fn(target, key, value));
                return true;
            },
        });
        cache.set(target, proxy);
        return proxy;
    }
    return wrap(object) as T & IObservable;
}
export function observable() {
    return <T extends new (...args: any[]) => object>(ctor: T) =>
        new Proxy(ctor, {
            construct(target, args, newTarget) {
                return observableWrapper(Reflect.construct(target, args, newTarget));
            },
        });
}

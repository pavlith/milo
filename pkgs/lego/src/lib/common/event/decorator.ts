import { EventBus } from './eventBus';

export function emit(name: string) {
    return function <This, A extends unknown[], R>(
        method: (this: This, ...args: A) => R,
        _context: ClassMethodDecoratorContext<This, (this: This, ...args: A) => R>
    ) {
        return function (this: This, ...args: A) {
            const result = method.apply(this, args);
            EventBus.emit(name, args);
            return result;
        };
    };
}

const subscriptions = new WeakMap<object, Set<() => void>>();
export function subscribe(name: string | string[]) {
    return function <This extends object, A extends unknown[], R>(
        method: (this: This, ...args: A) => R,
        context: ClassMethodDecoratorContext<This, (this: This, ...args: A) => R>
    ) {
        context.addInitializer(function () {
            const cleanup = subscriptions.get(this) ?? new Set<() => void>();
            cleanup.add(EventBus.subscribe(name, method.bind(this)));
            subscriptions.set(this, cleanup);
        });
    };
}
export function disposeSubscriptions(instance: object) {
    subscriptions.get(instance)?.forEach((dispose) => dispose());
    subscriptions.delete(instance);
}

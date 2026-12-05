import type { Component } from "svelte";

/** A caller-owned catalog of trusted, typed presentation components. */
export type PresenterCatalog<T> = Readonly<Record<string, Component<{ value: T }>>>;

export function resolvePresenter<T>(catalog: PresenterCatalog<T>, kind: string): Component<{ value: T }> | undefined {
    return Object.hasOwn(catalog, kind) ? catalog[kind] : undefined;
}

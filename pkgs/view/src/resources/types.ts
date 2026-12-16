/** UI-only picker contract. Callers own resource identity, transport and authorization. */
export type ResourcePickerProvider<K extends string> = { value: K; title?: { en: string; ru: string }; icon?: string };
export type ResourcePickerItem = { id: string; label: string; detail?: string };
export type ResourcePickerSelection<K extends string = string> = { provider: K; item: ResourcePickerItem };
export type ResourcePickerLabels = {
    type: string;
    search: string;
    find: string;
    loading: string;
    failed: string;
    empty: string;
    noProviders: string;
    retry: string;
    cancel: string;
    more?: string;
    selected?: string;
    remove?: string;
};

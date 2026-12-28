// Adapted from Temphia lib/core/form/{form.ts,auto_form.svelte} and
// lib/services/data/table/dirty_service.ts (cbe8c197). See Temphia-LICENSE.
export type FormValues<V> = Record<string, V>;
export interface FormItem<V> {
    id: string;
    name: string;
    required?: boolean;
    disabled?: boolean;
    defaultValue: V;
    visible?: (values: Readonly<FormValues<V>>) => boolean;
    validate?: (value: V, values: Readonly<FormValues<V>>) => string | undefined;
}

export function formDefaults<V>(fields: readonly FormItem<V>[], source: FormValues<V>): FormValues<V> {
    return Object.fromEntries(fields.map(field => [
        field.id, Object.hasOwn(source, field.id) ? source[field.id] : field.defaultValue,
    ]));
}

export function activeFields<V, F extends FormItem<V>>(fields: readonly F[], values: FormValues<V>) {
    return fields.filter(field => field.visible?.(values) ?? true);
}

export function formErrors<V>(fields: readonly FormItem<V>[], values: FormValues<V>) {
    return Object.fromEntries(activeFields(fields, values).map(field => [
        field.id, field.disabled ? undefined : field.validate?.(values[field.id], values),
    ]));
}

// Only send modified keys on update. Reverting a JSON value clears its dirty flag.
export function formChanges<V>(fields: readonly FormItem<V>[], original: FormValues<V>, values: FormValues<V>) {
    return Object.fromEntries(activeFields(fields, values)
        .filter(field => !field.disabled && JSON.stringify(original[field.id]) !== JSON.stringify(values[field.id]))
        .map(field => [field.id, values[field.id]]));
}

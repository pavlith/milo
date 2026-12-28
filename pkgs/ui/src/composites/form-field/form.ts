// Adapted from Temphia lib/core/form/{form.ts,auto_form.svelte} and
// lib/services/data/table/dirty_service.ts (cbe8c197). See Temphia-LICENSE.
export type FormValues<V> = Record<string, V>;
export interface FormControl {
    id: string;
    disabled?: boolean;
    required?: boolean;
    "aria-invalid"?: true;
    "aria-describedby"?: string;
}

export interface FormItem<V> {
    id: string;
    name: string;
    required?: boolean;
    description?: string;
    hint?: string;
    disabled?: boolean | ((values: Readonly<FormValues<V>>) => boolean);
    requiredMessage?: string;
    defaultValue: V;
    visible?: (values: Readonly<FormValues<V>>) => boolean;
    validate?: (value: V, values: Readonly<FormValues<V>>) => string | undefined;
}

export function formDefaults<V>(fields: readonly FormItem<V>[], source: FormValues<V> = {}): FormValues<V> {
    return Object.fromEntries(fields.map(field => [
        field.id, Object.hasOwn(source, field.id) ? source[field.id] : field.defaultValue,
    ]));
}

export function activeFields<V, F extends FormItem<V>>(fields: readonly F[], values: FormValues<V>) {
    return fields.filter(field => field.visible?.(values) ?? true);
}

export function fieldDisabled<V>(field: FormItem<V>, values: FormValues<V>) {
    return typeof field.disabled === "function" ? field.disabled(values) : !!field.disabled;
}

function fieldError<V>(field: FormItem<V>, values: FormValues<V>, locale: "en" | "ru") {
    if (fieldDisabled(field, values)) return;
    const value = values[field.id];
    const issue = field.validate?.(value, values);
    if (issue) return issue;
    if (field.required && (value == null || (typeof value === "string" && !value.trim()) ||
        (Array.isArray(value) && !value.length))) {
        return field.requiredMessage ?? (locale === "ru" ? "Обязательное поле" : "Required field");
    }
}

export function formErrors<V>(fields: readonly FormItem<V>[], values: FormValues<V>, locale: "en" | "ru" = "en") {
    return Object.fromEntries(activeFields(fields, values).map(field => [
        field.id, fieldError(field, values, locale),
    ]));
}

// Only send modified keys on update. Reverting a JSON value clears its dirty flag.
export function formChanges<V>(fields: readonly FormItem<V>[], original: FormValues<V>, values: FormValues<V>) {
    return Object.fromEntries(activeFields(fields, values)
        .filter(field => !fieldDisabled(field, values) && JSON.stringify(original[field.id]) !== JSON.stringify(values[field.id]))
        .map(field => [field.id, values[field.id]]));
}

// JSON drafts use independent snapshots, including arrays edited in place by custom controls.
// Wrap the returned plain object in $state when rendering it in Svelte.
export function createForm<T extends object>(
    fields: readonly (FormItem<T[keyof T]> & { id: keyof T & string })[],
    initial: Partial<T>,
    mode: "immediate" | "explicit",
    commit: (patch: Partial<T>) => void | Promise<void>,
    locale: "en" | "ru" = "en",
) {
    type V = T[keyof T];
    const copy = <U>(value: U): U => JSON.parse(JSON.stringify(value));
    const values = (value: Partial<T>) => value as FormValues<V>;
    const baseline = formDefaults(fields, values(initial)) as T;
    return {
        original: copy(baseline),
        values: copy(baseline),
        disabled: false,
        loading: false,
        saving: false,
        failed: false,
        errors() { return formErrors(fields, values(this.values), locale); },
        changes() { return formChanges(fields, values(this.original), values(this.values)) as Partial<T>; },
        dirty() { return Object.keys(this.changes()).length > 0; },
        reset() {
            if (this.saving) return;
            this.values = copy(this.original);
            this.failed = false;
        },
        async change<K extends keyof T & string>(id: K, value: T[K]) {
            const field = fields.find(item => item.id === id);
            const current = values(this.values);
            if (this.disabled || this.loading || this.saving || !field || field.visible?.(current) === false || fieldDisabled(field, current)) return false;
            this.values[id] = value;
            this.failed = false;
            return mode === "explicit" || this.save(id);
        },
        async save(id?: keyof T & string) {
            if (this.disabled || this.loading || this.saving) return false;
            const changes = this.changes();
            let patch = changes;
            if (mode === "immediate" && id !== undefined) {
                patch = Object.hasOwn(changes, id) ? { [id]: changes[id] } as Partial<T> : {};
                if (this.errors()[id]) return false;
            } else if (Object.values(this.errors()).some(Boolean)) return false;
            this.failed = false;
            if (!Object.keys(patch).length) return true;
            const snapshot = copy(patch);
            this.saving = true;
            try {
                await commit(copy(snapshot));
                this.original = { ...this.original, ...snapshot };
                return true;
            } catch {
                this.failed = true;
                return false;
            } finally { this.saving = false; }
        },
    };
}

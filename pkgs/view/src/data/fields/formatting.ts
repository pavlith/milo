import type { Field, JSONValue } from "@milo-platform/data-contract/data";
export function formatValue(field: Field, value: JSONValue | undefined, locale: "en" | "ru" = "en"): string {
    if (value === null || value === undefined) return "—";
    if (field.kind === "currency" && typeof value === "number" && field.config?.currency) {
        return new Intl.NumberFormat(locale, {
            style: "currency",
            currency: field.config.currency,
            minimumFractionDigits: field.config.precision ?? 0,
            maximumFractionDigits: field.config.precision ?? 0,
        }).format(value / 10 ** (field.config.precision ?? 0));
    }
    if (field.kind === "select" && typeof value === "string") return field.config?.optionLabels?.[value] ?? value;
    if (field.kind === "multiselect" && Array.isArray(value))
        return value
            .map((v) => (typeof v === "string" ? (field.config?.optionLabels?.[v] ?? v) : String(v)))
            .join(", ");
    if (field.kind === "checkbox") return value ? (locale === "ru" ? "Да" : "Yes") : locale === "ru" ? "Нет" : "No";
    if (field.kind === "number" && typeof value === "number") return new Intl.NumberFormat(locale).format(value);
    if (field.kind === "date" && typeof value === "string" && !Number.isNaN(Date.parse(value)))
        return new Intl.DateTimeFormat(locale, { timeZone: "UTC" }).format(new Date(value));
    if (field.kind === "datetime" && typeof value === "string" && !Number.isNaN(Date.parse(value)))
        return new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short" }).format(new Date(value));
    if (Array.isArray(value))
        return value.map((v) => (typeof v === "object" ? JSON.stringify(v) : String(v))).join(", ");
    return typeof value === "object" ? JSON.stringify(value) : String(value);
}

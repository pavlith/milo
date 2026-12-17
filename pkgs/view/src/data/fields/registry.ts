import type { FieldKind, Field } from "@milo-platform/data-contract/data";

export type FieldDefinition = {
    title: { en: string; ru: string };
    icon: string;
    editor:
        | "text"
        | "textarea"
        | "number"
        | "checkbox"
        | "date"
        | "datetime"
        | "select"
        | "multiselect"
        | "json"
        | "reference"
        | "references"
        | "color";
    operators: readonly string[];
    sortable: boolean;
};
const eq = ["eq", "ne", "in", "notIn", "isNull", "isNotNull"];
const ordered = [...eq, "lt", "lte", "gt", "gte", "between"];
const text = [...ordered, "contains", "notContains", "startsWith", "endsWith"];
const array = ["has", "hasAny", "hasAll", "isNull", "isNotNull"];
const define = (
    en: string,
    ru: string,
    icon: string,
    editor: FieldDefinition["editor"],
    operators: readonly string[],
    sortable = true,
): FieldDefinition => ({ title: { en, ru }, icon, editor, operators, sortable });
/** Presentation metadata for every physical kind accepted by the canonical SDK. */
export const fieldRegistry = {
    integer: define("Integer", "Целое число", "hash", "number", ordered),
    duration: define("Duration (milliseconds)", "Длительность (миллисекунды)", "clock", "number", ordered),
    url: define("URL", "URL", "link", "text", eq),
    multireference: define("References", "Ссылки", "links", "references", array, false),
    text: define("Text", "Текст", "text", "text", text),
    longtext: define("Long text", "Длинный текст", "align-left", "textarea", text),
    number: define("Number", "Число", "hash", "number", ordered),
    checkbox: define("Checkbox", "Флажок", "check-square", "checkbox", eq),
    date: define("Date", "Дата", "calendar", "date", ordered),
    datetime: define("Date and time", "Дата и время", "clock", "datetime", ordered),
    email: define("Email", "Эл. почта", "mail", "text", [...eq, "contains", "notContains", "startsWith", "endsWith"]),
    phone: define("Phone", "Телефон", "phone", "text", [...eq, "contains", "notContains", "startsWith", "endsWith"]),
    select: define("Select", "Выбор", "list", "select", eq),
    multiselect: define("Multi-select", "Множественный выбор", "list-checks", "multiselect", array, false),
    currency: define("Currency (minor units)", "Деньги (младшие единицы)", "banknote", "number", ordered),
    color: define("Color", "Цвет", "palette", "color", eq),
    location: define(
        "Location [longitude, latitude]",
        "Место [долгота, широта]",
        "map-pin",
        "json",
        ["isNull", "isNotNull"],
        false,
    ),
    json: define("JSON", "JSON", "braces", "json", ["isNull", "isNotNull"], false),
    reference: define("Reference", "Ссылка", "link", "reference", eq),
    file: define("File", "Файл", "file", "reference", eq),
    multifile: define("Files", "Файлы", "files", "references", array, false),
} satisfies Record<FieldKind, FieldDefinition>;

export function defaultValue(field: Field) {
    if (field.config?.default !== undefined) return structuredClone(field.config.default);
    if (!field.required) return null;
    switch (field.kind) {
        case "checkbox":
            return false;
        case "number":
        case "integer": case "duration": case "currency":
            return 0;
        case "multiselect":
        case "multireference": case "multifile":
            return [];
        case "select":
            return field.options?.[0] ?? null;
        default:
            return null;
    }
}

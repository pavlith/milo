import type { Field, JSONValue } from "@milo-platform/data-contract/data";
import { parseResourceRef } from "@milo-platform/data-contract/resource";

export type ValidationCode = "required" | "invalid" | "size";
const bytes = (value: string) => new TextEncoder().encode(value).length;
export function validateValue(field: Field, value: JSONValue | undefined): ValidationCode | undefined {
    if (value === null || value === undefined) return field.required ? "required" : undefined;
    const raw = JSON.stringify(value);
    if (bytes(raw) > 65536) return "size";
    const string = typeof value === "string";
    if (string && /[\u0000-\u0008\u000b-\u001f\u007f]/u.test(value)) return "invalid";
    let valid = false;
    switch (field.kind) {
        case "text":
            valid = string && bytes(value) <= 4096;
            break;
        case "longtext":
            valid = string;
            break;
        case "number":
            valid = typeof value === "number" && Number.isFinite(value);
            break;
        case "integer": case "duration": case "currency":
            valid = typeof value === "number" && Number.isSafeInteger(value);
            break;
        case "checkbox":
            valid = typeof value === "boolean";
            break;
        case "date":
            valid =
                string &&
                /^\d{4}-\d{2}-\d{2}$/.test(value) &&
                !Number.isNaN(Date.parse(value)) &&
                new Date(value).toISOString().slice(0, 10) === value;
            break;
        case "datetime":
            valid =
                string && /^\d{4}-\d{2}-\d{2}T.*(?:Z|[+-]\d{2}:\d{2})$/.test(value) && !Number.isNaN(Date.parse(value));
            break;
        case "url":
            if (string) { try { const u = new URL(value); valid = (u.protocol === "https:" || u.protocol === "http:") && !!u.hostname && !u.username && !u.password; } catch { valid = false; } } break;
        case "email":
            valid = string && bytes(value) <= 254 && /^[^\s@<>]+@[^\s@<>]+$/.test(value);
            break;
        case "phone":
            valid = string && /^\+?[0-9][0-9 ()-]{2,30}$/.test(value);
            break;
        case "color":
            valid = string && /^#[0-9a-f]{6}$/i.test(value);
            break;
        case "select":
            valid = string && !!field.options?.includes(value);
            break;
        case "multiselect":
            valid =
                Array.isArray(value) &&
                value.length <= 128 &&
                new Set(value).size === value.length &&
                value.every((v) => typeof v === "string" && field.options?.includes(v));
            break;
        case "file":
        case "reference":
            valid = string && !!parseResourceRef(value);
            break;
        case "multireference": case "multifile":
            valid =
                Array.isArray(value) &&
                value.length <= 128 &&
                new Set(value).size === value.length &&
                value.every((v) => typeof v === "string" && !!parseResourceRef(v));
            break;
        case "location":
            valid =
                Array.isArray(value) &&
                value.length === 2 &&
                typeof value[0] === "number" &&
                typeof value[1] === "number" &&
                Number.isFinite(value[0]) &&
                Number.isFinite(value[1]) &&
                Math.abs(value[0]) <= 180 &&
                Math.abs(value[1]) <= 90;
            break;
        case "json":
            valid = true;
    }
    if (valid && ["reference", "multireference", "file", "multifile"].includes(field.kind)) {
        const refs = Array.isArray(value) ? value : [value];
        valid = refs.every((v) => {
            const ref = typeof v === "string" ? parseResourceRef(v) : undefined;
            return !!ref && allowsResource(field, ref);
        });
    }
    return valid ? undefined : "invalid";
}

export function allowsResource(field: Field, ref: { owner: string; type: string }) {
    return (!field.config?.allowedOwners?.length || field.config.allowedOwners.includes(ref.owner)) &&
        (!field.config?.allowedTypes?.length || field.config.allowedTypes.includes(ref.type));
}

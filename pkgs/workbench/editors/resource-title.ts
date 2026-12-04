import type { LocalizedText } from "../model/text.ts";

// Resource labels are plain extension-owned text, not Core translation keys.
export function resourceTitle(value: unknown): LocalizedText | undefined {
    if (!value || typeof value !== "object" || Array.isArray(value)) return;
    if (Object.keys(value).some((key) => key !== "en" && key !== "ru")) return;
    const { en, ru } = value as { en?: unknown; ru?: unknown };
    const valid = (text: unknown): text is string =>
        typeof text === "string" && text.length <= 160 && !!text.trim() &&
        !/[\u0000-\u001f\u007f]/.test(text);
    if (!valid(en) || (ru !== undefined && !valid(ru))) return;
    return Object.freeze({ en: en.trim(), ...(typeof ru === "string" ? { ru: ru.trim() } : {}) });
}

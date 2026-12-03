import type { Locale } from "./client";

export function senderParts(value: string) {
    const raw = value.trim();
    const match = /^(.*?)\s*<([^<>\s]+@[^<>\s]+)>$/.exec(raw);
    if (match) return { name: match[1].trim().replace(/^"|"$/g, ""), address: match[2] };
    return raw.includes("@") && !/\s/.test(raw) ? { name: "", address: raw } : { name: raw, address: "" };
}

export function senderInitials(value: string): string {
    const { name, address } = senderParts(value);
    const words = (name || address.split("@")[0]).split(/[\s._-]+/u).filter(Boolean);
    return words.slice(0, 2).map((word) => Array.from(word)[0].toLocaleUpperCase()).join("") || "?";
}

export function listDate(locale: Locale, seconds: number, now: number): string {
    if (!seconds) return "";
    const date = new Date(seconds * 1000);
    if (!Number.isFinite(date.getTime())) return "";
    const today = new Date(now);
    const day = (value: Date) => Date.UTC(value.getFullYear(), value.getMonth(), value.getDate()) / 86_400_000;
    const age = day(today) - day(date);
    if (age === 0) return new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit" }).format(date);
    if (age === 1) return new Intl.RelativeTimeFormat(locale, { numeric: "auto" }).format(-1, "day");
    return new Intl.DateTimeFormat(locale, { month: "short", day: "numeric", ...(date.getFullYear() !== today.getFullYear() ? { year: "numeric" as const } : {}) }).format(date);
}

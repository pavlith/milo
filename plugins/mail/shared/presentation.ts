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

function calendarDay(value: Date) {
    return Date.UTC(value.getFullYear(), value.getMonth(), value.getDate()) / 86_400_000;
}

// Reuse Intl instances across every row in the same list.
export function listDateFormatter(locale: Locale, now: number) {
    const today = new Date(now);
    const day = calendarDay(today);
    const time = new Intl.DateTimeFormat(locale, { hour: "2-digit", minute: "2-digit" });
    const short = new Intl.DateTimeFormat(locale, { month: "short", day: "numeric" });
    const full = new Intl.DateTimeFormat(locale, { year: "numeric", month: "short", day: "numeric" });
    const relative = new Intl.RelativeTimeFormat(locale, { numeric: "auto" });
    return (seconds: number): string => {
        if (!seconds) return "";
        const date = new Date(seconds * 1000);
        if (!Number.isFinite(date.getTime())) return "";
        const age = day - calendarDay(date);
        if (age === 0) return time.format(date);
        if (age === 1) return relative.format(-1, "day");
        return (date.getFullYear() === today.getFullYear() ? short : full).format(date);
    };
}

export function listDate(locale: Locale, seconds: number, now: number): string {
    return listDateFormatter(locale, now)(seconds);
}

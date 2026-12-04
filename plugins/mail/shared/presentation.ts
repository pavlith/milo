export { listDate, listDateFormatter } from "@milo-platform/view/dates";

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

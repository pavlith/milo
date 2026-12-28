import { collectAppearanceColors, normalizeDensity } from "@milo-platform/theme/appearance";
import type { Appearance, Surface } from "@milo-platform/plugin-ui";

const policy = [
    "default-src 'none'",
    "script-src 'unsafe-inline'",
    "style-src 'unsafe-inline'",
    "img-src data:",
    "font-src data:",
    "base-uri 'none'",
    "form-action 'none'",
].join("; ");

/** Per-frame bootstrap. Only the original document is shared across mounts. */
export function surfaceDocument(html: string, nonce: string, kind: Surface["kind"], appearance: Appearance) {
    if (!/^[a-f0-9]{48}$/.test(nonce)) throw new Error("Invalid bridge nonce");
    const theme = appearance.theme === "dark" ? "dark" : "light";
    const density = normalizeDensity(appearance.density) ?? "compact";
    const locale = appearance.locale === "ru" ? "ru" : "en";
    const colors = collectAppearanceColors(token => {
        const value = appearance.colors?.[token];
        return typeof value === "string" && !/[<>{};]/.test(value) ? value : undefined;
    });
    const sidebar = kind === "view";
    const background = (sidebar ? colors.sidebar : undefined) ?? colors.background ??
        (theme === "dark" ? "#18181b" : "#ffffff");
    const foreground = (sidebar ? colors["sidebar-foreground"] : undefined) ?? colors.foreground ??
        (theme === "dark" ? "#fafafa" : "#18181b");
    const tokens = Object.entries(colors).map(([name, value]) => "--" + name + ":" + value).join(";");
    return '<!doctype html><html lang="' + locale + '" class="' + theme + '" data-density="' + density + '">' +
        '<head><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="' + policy + '">' +
        '<meta name="milo-bridge" content="' + nonce + '"><style>html{color-scheme:' + theme +
        ';background-color:' + background + ';color:' + foreground + ';' + tokens + '}</style>' + html;
}

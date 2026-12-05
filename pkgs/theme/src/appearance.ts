// The original API v1 tuple remains available through the extension SDK.
export const colorTokens = [
    "background", "foreground", "sidebar", "sidebar-foreground", "muted", "muted-foreground",
    "border", "input", "selection", "selection-foreground", "accent", "accent-foreground",
    "ring", "destructive", "primary", "primary-foreground",
] as const;

export const appearanceColorTokens = [
    ...colorTokens, "popover", "popover-foreground", "secondary", "secondary-foreground",
    "primary-hover", "primary-active", "pressed", "destructive-foreground",
    "sidebar-accent", "sidebar-accent-foreground", "sidebar-border", "sidebar-ring",
    "status-info", "status-success", "status-warning", "status-warning-background", "status-error", "scrim",
] as const;

export type AppearanceColors = Partial<Record<(typeof appearanceColorTokens)[number], string>>;
export type Density = "compact" | "comfortable" | "touch";

export function normalizeDensity(value: unknown): Density | undefined {
    if (value === "compact" || value === "comfortable" || value === "touch") return value;
}

export function collectAppearanceColors(read: (token: (typeof appearanceColorTokens)[number]) => unknown): AppearanceColors {
    const colors: AppearanceColors = {};
    for (const token of appearanceColorTokens) {
        const raw = read(token);
        if (typeof raw !== "string" || raw.length > 96) continue;
        const value = raw.trim();
        if (!value ||
            /(?:var|env|attr)\s*\(|^(?:inherit|initial|unset|revert(?:-layer)?|currentcolor)$/i.test(value)) continue;
        if (globalThis.CSS?.supports("color", value)) colors[token] = value;
    }
    return colors;
}

export const tooltipDelay = 450;

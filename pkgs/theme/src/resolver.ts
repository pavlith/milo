/** Minimal color source shared by standalone Workbenches and host adapters. */
export interface ThemeColors {
    mode: 'light' | 'dark' | 'high-contrast';
    colors?: Readonly<Record<string, string>>;
}

// Only accept hex colors from imported VS Code sources. Never interpolate arbitrary CSS.
function color(value: string | undefined, fallback: string): string {
    return value && /^#(?:[\da-f]{3}|[\da-f]{4}|[\da-f]{6}|[\da-f]{8})$/i.test(value) ? value : fallback;
}
export function resolveThemeColors(source: ThemeColors): Record<string, string> {
    const light = source.mode === 'light';
    const contrast = source.mode === 'high-contrast';
    const c = source.colors ?? {};
    const background = color(c['editor.background'], light ? '#ffffff' : contrast ? '#000000' : '#1e1e1e');
    const foreground = color(c['editor.foreground'], light ? '#262933' : '#dedfe4');
    const sidebar = color(c['sideBar.background'], light ? '#f4f5f7' : contrast ? '#000000' : '#191b20');
    const border = color(c['panel.border'], contrast ? '#ffffff' : light ? '#cdd2db' : '#32343a');
    const primary = color(c['focusBorder'], light ? '#005ba3' : contrast ? '#ffff00' : '#7dd3fc');
    const selection = color(c['list.activeSelectionBackground'], light ? '#c9e6ff' : '#24374a');
    const muted = color(c['list.hoverBackground'], light ? '#e1e5eb' : '#30333c');
    const tokens: Record<string, string> = {
        background: sidebar, foreground, card: background, 'card-foreground': foreground,
        popover: color(c['menu.background'], sidebar), 'popover-foreground': color(c['menu.foreground'], foreground),
        primary, 'primary-foreground': light ? '#ffffff' : '#121416',
        'primary-hover': primary, 'primary-active': primary,
        secondary: muted, 'secondary-foreground': foreground,
        muted, 'muted-foreground': color(c['descriptionForeground'], light ? '#515765' : '#a6abb4'),
        accent: selection, 'accent-foreground': color(c['list.activeSelectionForeground'], foreground),
        selection, 'selection-foreground': color(c['list.activeSelectionForeground'], foreground),
        pressed: selection, destructive: light ? '#be123c' : '#fb7185', 'destructive-foreground': '#ffffff',
        border, input: color(c['input.border'], border), ring: primary, scrim: '#00000080',
        sidebar, 'sidebar-foreground': foreground, 'sidebar-accent': selection,
        'sidebar-accent-foreground': foreground, 'sidebar-border': border, 'sidebar-ring': primary,
        'status-info': primary, 'status-success': foreground, 'status-warning': primary,
        'status-warning-background': selection, 'status-error': light ? '#be123c' : '#fb7185',
        'workbench-background': background, 'workbench-foreground': foreground, 'workbench-border': border,
        'workbench-header': color(c['titleBar.activeBackground'], sidebar), 'workbench-sidebar': sidebar,
        'workbench-activity-bar': color(c['activityBar.background'], sidebar),
        'workbench-status-bar': color(c['statusBar.background'], sidebar),
        'workbench-panel': color(c['panel.background'], background), 'workbench-editor': background,
        'workbench-tab': color(c['tab.inactiveBackground'], sidebar),
        'workbench-tab-active': color(c['tab.activeBackground'], background),
        'workbench-selection': selection, 'workbench-focus': primary, 'workbench-resizer': border,
    };
    return tokens;
}
export function themeColorsStyle(source: ThemeColors): string {
    return Object.entries(resolveThemeColors(source)).map(([key, value]) => `--${key}:${value}`).join(';');
}

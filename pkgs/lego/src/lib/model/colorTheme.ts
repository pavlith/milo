export interface IColors {
    [colorId: string]: string;
}
export interface TokenColor extends Object {
    name?: string;
    scope?: string | string[];
    settings?: object;
}

export enum ColorScheme {
    DARK = 'dark',
    LIGHT = 'light',
    HIGH_CONTRAST = 'hc',
}

export enum ColorThemeMode {
    dark = 'dark',
    light = 'light',
}

export enum ColorThemeEvent {
    onChange = 'colorTheme.onChange',
}

export interface IColorTheme {
    id: string;
    label: string;
    name?: string;
    uiTheme?: string;
    path?: string;
    description?: string;
    type?: ColorScheme;
    colors?: IColors;
    tokenColors?: TokenColor[];
    semanticHighlighting?: boolean;
}

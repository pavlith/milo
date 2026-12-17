import { getContext, setContext } from 'svelte';

const themeScope = Symbol('ide-theme-scope');
export function provideThemeScope(variables: () => string) {
    setContext(themeScope, variables);
}
export function useThemeScope(): (() => string) | undefined {
    return getContext(themeScope);
}

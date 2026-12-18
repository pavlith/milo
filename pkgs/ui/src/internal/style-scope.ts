import { getContext, setContext } from "svelte";

/** Host-owned presentation inherited by overlays rendered outside their DOM subtree. */
export interface UIStyleScope {
    className?: string;
    density?: () => "compact" | "comfortable" | "touch";
    style: () => string;
}
const key = Symbol("ui.style-scope");
export function provideUIStyleScope(scope: UIStyleScope): void {
    setContext(key, scope);
}
export function useUIStyleScope(): UIStyleScope | undefined {
    return getContext(key);
}

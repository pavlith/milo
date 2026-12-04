import { tick } from "svelte";

export function dialogOrigin(focused: HTMLElement, byID: (id: string) => HTMLElement | null) {
    const trigger = focused.closest('[data-slot="menubar-content"]')?.getAttribute("aria-labelledby");
    return trigger ? byID(trigger) : focused;
}

export function dialogFocus(fallback: string) {
    let origin: HTMLElement | null = null;

    return {
        capture() {
            const focused = document.activeElement;
            origin =
                focused instanceof HTMLElement && focused !== document.body
                    ? dialogOrigin(focused, (id) => document.getElementById(id))
                    : null;
        },
        restore(event: Event) {
            event.preventDefault();
            const target = origin;
            origin = null;
            void tick().then(() => {
                if (document.activeElement?.closest('[aria-modal="true"][data-state="open"]')) return;
                if (
                    target?.isConnected &&
                    !target.matches(':disabled, [aria-disabled="true"]') &&
                    !target.closest("[inert]")
                ) {
                    target.focus({ preventScroll: true });
                    if (document.activeElement === target) return;
                }
                document.querySelector<HTMLElement>(fallback)?.focus({ preventScroll: true });
            });
        },
    };
}

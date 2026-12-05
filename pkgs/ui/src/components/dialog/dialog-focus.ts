import { tick } from "svelte";

export function dialogOrigin(focused: HTMLElement, byID: (id: string) => HTMLElement | null) {
    const trigger = focused.closest('[data-slot="menubar-content"]')?.getAttribute("aria-labelledby");
    return trigger ? byID(trigger) : focused;
}

export function dialogFocus(fallback?: string | (() => HTMLElement | null | undefined)) {
    let origin: HTMLElement | null = null;
    let generation = 0;
    const focusable = (element: HTMLElement | null | undefined) =>
        !!element?.isConnected && !element.matches(':disabled, [aria-disabled="true"]') && !element.closest("[inert]");

    return {
        capture(from?: HTMLElement) {
            generation++;
            const focused = from ?? document.activeElement;
            origin =
                focused instanceof HTMLElement && focused !== document.body
                    ? dialogOrigin(focused, (id) => document.getElementById(id))
                    : null;
        },
        restore(event?: Event) {
            event?.preventDefault();
            const target = origin;
            origin = null;
            const current = ++generation;
            void tick().then(() => {
                if (current !== generation) return;
                const modalSelector = 'dialog:modal, [aria-modal="true"][data-state="open"]';
                const activeModal = document.activeElement?.closest(modalSelector);
                const next = focusable(target) ? target : null;
                if (activeModal && !activeModal.contains(next)) return;
                if (!activeModal && document.querySelector(modalSelector)) return;
                next?.focus({ preventScroll: true });
                if (next && document.activeElement === next) return;
                const alternate = typeof fallback === "function" ? fallback()
                    : fallback ? document.querySelector<HTMLElement>(fallback) : null;
                if (focusable(alternate) && (!activeModal || activeModal.contains(alternate ?? null))) {
                    alternate?.focus({ preventScroll: true });
                }
            });
        },
    };
}

import { tick } from "svelte";

export function dialogOrigin(focused: HTMLElement, byID: (id: string) => HTMLElement | null) {
    const trigger = focused.closest('[data-slot="menubar-content"]')?.getAttribute("aria-labelledby");
    return trigger ? byID(trigger) : focused;
}

export function dialogFocus(fallback?: string | (() => HTMLElement | null | undefined)) {
    let origin: HTMLElement | null = null;

    return {
        capture(from?: HTMLElement) {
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
            void tick().then(() => {
                const modalSelector = 'dialog:modal, [aria-modal="true"][data-state="open"]';
                const activeModal = document.activeElement?.closest(modalSelector);
                const next = target?.isConnected && !target.matches(':disabled, [aria-disabled="true"]') &&
                    !target.closest("[inert]") ? target : null;
                if (activeModal && !activeModal.contains(next)) return;
                if (!activeModal && document.querySelector(modalSelector)) return;
                next?.focus({ preventScroll: true });
                if (next && document.activeElement === next) return;
                const alternate = typeof fallback === "function" ? fallback()
                    : fallback ? document.querySelector<HTMLElement>(fallback) : null;
                if (!activeModal || activeModal.contains(alternate ?? null)) alternate?.focus({ preventScroll: true });
            });
        },
    };
}

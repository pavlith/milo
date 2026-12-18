import { writable } from "svelte/store";
import type { DialogContribution, DialogProps } from "../contributions.ts";

export function createContributedDialog(
    entry: DialogContribution, resource: string | undefined, dismiss: () => void
) {
    const confirming = writable(false);
    const preferredHeight = writable<number | undefined>(undefined);
    let resolve: ((discard: boolean) => void) | undefined;
    let pending: Promise<boolean> | undefined;
    let dirty = false;
    let saving = false;
    let handingOff = false;
    let handedOff = false;
    let closed = false;

    function respond(discard: boolean) {
        const done = resolve;
        resolve = undefined;
        pending = undefined;
        confirming.set(false);
        done?.(discard);
    }
    function close() {
        if (closed) return;
        closed = true;
        respond(true);
        dismiss();
    }
    function requestClose(): Promise<boolean> {
        if (closed) return Promise.resolve(true);
        if (saving || handingOff) return Promise.resolve(false);
        if (!dirty) {
            close();
            return Promise.resolve(true);
        }
        if (!pending) {
            pending = new Promise((done) => { resolve = done; });
            confirming.set(true);
        }
        return pending;
    }

    async function handoff(run: () => Promise<boolean>) {
        if (closed || dirty || saving || pending || handingOff) return false;
        handingOff = true;
        let opened = false;
        try {
            opened = await run();
        } finally {
            handingOff = false;
        }
        // Never complete a dirty dialog on behalf of an editor route.
        if (opened && !closed) {
            handedOff = !dirty && !saving;
            void requestClose();
        }
        return opened;
    }

    const props: DialogProps = {
        resource,
        setStatus(nextDirty, nextSaving) {
            dirty = nextDirty;
            saving = nextSaving;
        },
        setHeight(height) {
            if (Number.isFinite(height) && height >= 80 && height <= 20000) preferredHeight.set(Math.round(height));
        },
        requestClose: () => { void requestClose(); },
        complete: close,
    };

    return {
        entry, props, confirming, preferredHeight, requestClose, close, handoff,
        get handedOff() { return handedOff; },
        decide(discard: boolean) {
            if (discard && !saving) close();
            else respond(false);
        },
    };
}

export type ContributedDialog = ReturnType<typeof createContributedDialog>;

/** One trusted confirmation at a time, shared across every plugin activation.
 * Closing the frame or revoking its grant during confirmation cannot launch. */
export function createExternalLinkGate(
    confirm: (url: string, owner: string, locale: "en" | "ru") => Promise<boolean>,
    launch: (url: string) => Promise<void>,
) {
    let pending = false;
    return async (url: string, owner: string, locale: "en" | "ru", signal: AbortSignal,
        authorize: () => Promise<boolean>): Promise<boolean> => {
        if (pending || signal.aborted) return false;
        pending = true;
        try {
            if (!await confirm(url, owner, locale) || signal.aborted) return false;
            if (!await authorize() || signal.aborted) return false;
            await launch(url);
            return true;
        } finally { pending = false; }
    };
}

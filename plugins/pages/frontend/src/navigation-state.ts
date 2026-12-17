/** Restoring an existing selection must not undo the user's collapsed branches. */
export function navigationReveal(savedSelection: string | undefined, restoring: boolean) {
    let previous = savedSelection ?? "";
    return (selection: string) => {
        const changed = selection !== previous;
        previous = selection;
        return !restoring || changed;
    };
}

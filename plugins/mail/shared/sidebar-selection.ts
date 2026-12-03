// Workbench supplies active resources with the focused editor group first.
export function activeMailboxFolder(resources: readonly { id: string; resource: string }[], inboxId: string, messageId: string): string | undefined {
    for (const { id, resource } of resources) {
        if (id === inboxId && resource) return resource;
        if (id !== messageId) continue;
        try {
            const ref: unknown = JSON.parse(resource);
            if (Array.isArray(ref) && ref.length === 2 && typeof ref[0] === "string" && ref[0] &&
                typeof ref[1] === "number" && Number.isSafeInteger(ref[1]) && ref[1] > 0) return ref[0];
        } catch {
            // Invalid resources cannot select a folder.
        }
    }
    return undefined;
}

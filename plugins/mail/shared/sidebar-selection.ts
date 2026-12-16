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

/** The focused relevant editor wins; folders and drafts never select simultaneously. */
export function activeMailboxSelection(resources: readonly { id: string; resource: string }[], inboxId: string, messageId: string, composerId: string): { folder?: string; draft?: string } {
    for (const resource of resources) {
        if (resource.id === composerId && resource.resource) return { draft: resource.resource };
        const folder = activeMailboxFolder([resource], inboxId, messageId);
        if (folder) return { folder };
    }
    return {};
}

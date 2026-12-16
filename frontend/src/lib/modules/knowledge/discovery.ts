import { parseResourceRef } from "@milo-platform/plugin-ui/resource";

// The search provider's owner must match the canonical address. Never derive
// identities from editor actions, which may contain composite route values.
export function resourceAddress(item: { owner: string; resource?: string }): string | undefined {
    const uri = item.resource;
    if (!uri || parseResourceRef(uri)?.owner !== item.owner) return;
    return uri;
}

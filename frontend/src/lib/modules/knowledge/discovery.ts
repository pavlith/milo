// The search provider's owner must match the canonical address. Never derive
// identities from editor actions, which may contain composite route values.
export function resourceAddress(item: { owner: string; resource?: string }): string | undefined {
    const uri = item.resource;
    if (!uri || uri.length > 419) return;
    const match = /^milo:\/\/([a-z][a-z0-9-]*(?:\.[a-z][a-z0-9-]*)+)\/([a-z][a-z0-9-]*)\/([A-Za-z0-9][A-Za-z0-9._~:-]*)$/.exec(uri);
    if (!match || match[0] !== uri || match[1] !== item.owner ||
        match[1].length > 90 || match[2].length > 64 || match[3].length > 256) return;
    return uri;
}

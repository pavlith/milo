// Trusted native Agent context limits, verified against Knowledge by Go tests.
export const contextBudget = Object.freeze({
    bytes: 6000, estimatedTokens: 2048, resources: 12, relations: 24, depth: 2,
    fragments: 8, contentSources: 4, excerptBytes: 1024, providerCalls: 192, retrievalMillis: 30000,
});
const bytesPerToken = 3;
const tokenOverhead = 32;
export function estimateContextTokens(bytes: number): number {
    return bytes > 0 ? Math.ceil(bytes / bytesPerToken) + tokenOverhead : 0;
}

export type ContextBudgetUsage = { providerCalls: number; contentReads: number; elapsedMillis: number };

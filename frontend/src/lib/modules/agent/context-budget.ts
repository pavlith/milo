// Trusted native Agent context limits, mirrored by Knowledge's context_budget.go.
export const contextBudget = Object.freeze({
    bytes: 6000, estimatedTokens: 2048, resources: 12, relations: 24, depth: 2,
    fragments: 8, contentSources: 4, excerptBytes: 1024, providerCalls: 192, retrievalMillis: 30000,
});
export type ContextBudgetUsage = { providerCalls: number; contentReads: number; elapsedMillis: number };

package knowledge

import (
	"context"
	"sync/atomic"
	"time"
)

// Trusted Agent defaults. Request limits may be smaller; no model argument
// can change the byte, token, resource, relationship or provider budgets.
const (
	AgentContextMaxBytes = 6000
	AgentContextMaxTokens = 2048
	AgentContextMetadataTokens = 1000
	AgentContextMaxResources = 12
	AgentContextMaxRelations = 24
	AgentContextMaxDepth = 2
	MaxContentContextSources = 4
	MaxContentExcerptBytes = 1024
	MaxContentContextFragments = 8
	MaxContextProviderCalls = 192
	MaxContextRetrievalTime = 30 * time.Second
	// Keep enough provider calls for two final live checks of every node.
	contextVerificationReserve = 2 * MaxAIContextNodes
)

// ContextBudgetUsage is local receipt metadata, not content sent to a model.
type ContextBudgetUsage struct {
	ProviderCalls int `json:"providerCalls"`
	ContentReads int `json:"contentReads"`
	ElapsedMillis int64 `json:"elapsedMillis"`
}

type providerBudget struct {
	calls atomic.Int32
	contentReads atomic.Int32
	exhausted atomic.Bool
}

type providerBudgetKey struct{}
type verificationBudgetKey struct{}

func reserveContextProviderCall(ctx context.Context, content bool) error {
	if err := ctx.Err(); err != nil { return err }
	budget, _ := ctx.Value(providerBudgetKey{}).(*providerBudget)
	if budget == nil { return nil } // ordinary non-AI Knowledge operations
	limit := int32(MaxContextProviderCalls-contextVerificationReserve)
	if verify, _ := ctx.Value(verificationBudgetKey{}).(bool); verify { limit = MaxContextProviderCalls }
	for {
		current := budget.calls.Load()
		if current >= limit {
			budget.exhausted.Store(true)
			return ErrAIContextBudget
		}
		if budget.calls.CompareAndSwap(current,current+1) {
			if content { budget.contentReads.Add(1) }
			return nil
		}
	}
}

func verificationContext(ctx context.Context) context.Context {
	return context.WithValue(ctx,verificationBudgetKey{},true)
}

func contextProviderBudgetExhausted(ctx context.Context) bool {
	budget,_ := ctx.Value(providerBudgetKey{}).(*providerBudget)
	return budget != nil && budget.exhausted.Load()
}

// Retrieval has a separate deadline from the approval/egress lifetime.
func (a *AIContextAccess) retrievalContext() context.Context {
	if a != nil && a.grant != nil { return a.grant.retrieval }
	return a.Context()
}

func (a *AIContextAccess) BudgetUsage() (ContextBudgetUsage,error) {
	if a == nil || !a.grant.active() || a.retrievalContext().Err() != nil {
		return ContextBudgetUsage{},ErrAIContextAccess
	}
	elapsed := time.Since(a.grant.started)
	if elapsed > MaxContextRetrievalTime { return ContextBudgetUsage{},ErrAIContextBudget }
	return ContextBudgetUsage{
		ProviderCalls:int(a.grant.budget.calls.Load()),
		ContentReads:int(a.grant.budget.contentReads.Load()),
		ElapsedMillis:elapsed.Milliseconds(),
	},nil
}

package knowledge

import (
	"encoding/json"
	"errors"
	"sort"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// AIContextTokenOverhead is a fixed allowance for the context envelope.
// This heuristic is not a tokenizer or a bound on provider billing.
const (
	AIContextTokenOverhead      = 32
	AIContextBytesPerToken      = 3
	MaxAIContextEstimatedTokens = 4096
)

var ErrAIContextBudget = errors.New("AI resource context budget too small")

// EstimateAIContextTokens uses the actual escaped UTF-8 JSON byte count,
// not the number of characters. Provider-specific tokenization and the
// rest of the model conversation require separate budgeting.
func EstimateAIContextTokens(wireBytes int) int {
	if wireBytes <= 0 {
		return 0
	}
	return (wireBytes-1)/AIContextBytesPerToken + 1 + AIContextTokenOverhead
}

// AIContextAssembly is local to the trusted caller. JSON is the exact
// guarded encoding whose size was measured; Result is its source projection.
// Neither is a model transport or proof of continuing authorization.
type AIContextAssembly struct {
	Result          AIContextResult
	JSON            []byte
	Bytes           int
	EstimatedTokens int
}

// Assemble compacts a trusted traversal candidate within the approved byte
// budget and a host-selected estimated token limit. It cannot grant access
// or expand the approved request. All candidate endpoints must be in scope,
// even if they would later be omitted by the budget.
func (a *AIContextAccess) Assemble(candidate AIContextResult, maxEstimatedTokens int) (AIContextAssembly, error) {
	if a == nil || !a.grant.active() || !a.grant.used.Load() {
		return AIContextAssembly{}, ErrAIContextAccess
	}
	q := a.grant.request
	if maxEstimatedTokens < 1 || maxEstimatedTokens > MaxAIContextEstimatedTokens || !candidate.ValidFor(q) {
		return AIContextAssembly{}, ErrInvalid
	}
	for _, node := range candidate.Nodes {
		if !a.Allows(node.Resource.Ref, AIContextMetadata) {
			return AIContextAssembly{}, ErrAIContextAccess
		}
	}
	// Copy the input; rank nearby nodes first, with stable canonical tie breaks.
	nodes := append([]GraphNode{}, candidate.Nodes...)
	edges := append([]Relation{}, candidate.Edges...)
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].Depth != nodes[j].Depth {
			return nodes[i].Depth < nodes[j].Depth
		}
		return nodes[i].Resource.Ref.URI() < nodes[j].Resource.Ref.URI()
	})
	sort.Slice(edges, func(i, j int) bool {
		x, y := edges[i], edges[j]
		if x.Source != y.Source {
			return x.Source.URI() < y.Source.URI()
		}
		if x.Target != y.Target {
			return x.Target.URI() < y.Target.URI()
		}
		return x.Kind < y.Kind
	})
	fits := func(r AIContextResult) bool {
		data, err := json.Marshal(r)
		return err == nil && len(data) <= q.MaxBytes && EstimateAIContextTokens(len(data)) <= maxEstimatedTokens
	}
	finish := func(r AIContextResult) (AIContextAssembly, error) {
		data, err := a.Encode(r)
		if err != nil {
			return AIContextAssembly{}, err
		}
		tokens := EstimateAIContextTokens(len(data))
		if tokens > maxEstimatedTokens {
			return AIContextAssembly{}, ErrAIContextBudget
		}
		return AIContextAssembly{Result: r, JSON: data, Bytes: len(data), EstimatedTokens: tokens}, nil
	}
	full := candidate
	full.Nodes, full.Edges = nodes, edges
	if fits(full) {
		return finish(full)
	}

	// Start with an unmodified seed. Every added node must fit together with
	// at least one original direction-compatible parent edge.
	result := candidate
	result.Nodes = []GraphNode{nodes[0]}
	result.Edges = []Relation{}
	result.Truncated = true
	if !fits(result) {
		return AIContextAssembly{}, ErrAIContextBudget
	}
	depths := map[protocol.ResourceRef]int{q.Seed: 0}
	selected := make(map[Relation]bool, len(edges))
	for _, node := range nodes[1:] {
		if !a.grant.active() {
			return AIContextAssembly{}, ErrAIContextAccess
		}
		ref := node.Resource.Ref
		for _, edge := range edges {
			var parent protocol.ResourceRef
			switch {
			case q.Direction != Incoming && edge.Target == ref:
				parent = edge.Source
			case q.Direction != Outgoing && edge.Source == ref:
				parent = edge.Target
			default:
				continue
			}
			depth, exists := depths[parent]
			if !exists || depth != node.Depth-1 {
				continue
			}
			trial := result
			trial.Nodes = append(result.Nodes, node)
			trial.Edges = append(result.Edges, edge)
			if fits(trial) {
				result = trial
				depths[ref] = node.Depth
				selected[edge] = true
				break
			}
		}
	}
	// Preserve additional predicates and cycles only after the connected
	// node set has been selected; never introduce a dangling edge.
	for _, edge := range edges {
		if !a.grant.active() {
			return AIContextAssembly{}, ErrAIContextAccess
		}
		_, source := depths[edge.Source]
		_, target := depths[edge.Target]
		if selected[edge] || !source || !target {
			continue
		}
		trial := result
		trial.Edges = append(result.Edges, edge)
		if fits(trial) {
			result = trial
		}
	}
	return finish(result)
}

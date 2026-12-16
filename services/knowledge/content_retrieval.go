package knowledge

import (
	"encoding/json"
	"sort"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	MaxContentContextSources = 4
	MaxContentExcerptBytes = 1024
)

// ContentContext is the exact one-shot native payload. Only separately
// approved, revision-pinned excerpts from the supplied graph may be included.
type ContentContext struct {
	Graph AIContextResult `json:"graph"`
	Contents []protocol.ResourceContent `json:"contents"`
	Truncated bool `json:"truncated"`
	Incomplete bool `json:"incomplete"`
}

type ContentContextAssembly struct {
	Result ContentContext
	JSON []byte
	Bytes int
	EstimatedTokens int
}

// AssembleContentContext combines existing FTS/graph discovery ordering with
// verified traversal depth. Search snippets are never used as source text.
// Explicit content approvals, not a metadata grant, authorize each read.
func (s *Service) AssembleContentContext(access *AIContextAccess, graph AIContextAssembly, query string, grants map[protocol.ResourceRef]*ContentApproval, maxTokens int) (ContentContextAssembly, error) {
	if access == nil || !access.grant.active() || !access.grant.used.Load() ||
		maxTokens < 1 || maxTokens > MaxAIContextEstimatedTokens || len(grants) > MaxAIContextNodes {
		return ContentContextAssembly{}, ErrAIContextAccess
	}
	q := access.grant.request
	if _, err := access.Encode(graph.Result); err != nil { return ContentContextAssembly{}, err }
	nodes := append([]GraphNode(nil), graph.Result.Nodes...)
	approved := make(map[protocol.ResourceRef]GraphNode)
	for _, node := range nodes {
		ref := node.Resource.Ref
		g := grants[ref]
		if g == nil { continue }
		if g.grant == nil || g.Context().Err() != nil ||
			g.grant.request.Ref != ref || g.grant.request.Revision != node.Resource.Revision ||
			g.grant.request.MaxBytes > MaxContentExcerptBytes {
			return ContentContextAssembly{}, ErrAIContextAccess
		}
		approved[ref] = node
	}
	if len(approved) != len(grants) { return ContentContextAssembly{}, ErrAIContextAccess }
	allow := func(ref protocol.ResourceRef) bool {
		_, ok := approved[ref]
		return ok && access.Allows(ref, AIContextMetadata) && grants[ref].Context().Err() == nil
	}
	ctx := access.Context()
	result := ContentContext{Graph: graph.Result, Contents: []protocol.ResourceContent{}, Truncated: graph.Result.Truncated, Incomplete: graph.Result.Incomplete || len(approved) != len(nodes)}
	rank := map[protocol.ResourceRef]int{}
	if query != "" && len(approved) != 0 {
		hits, err := s.SearchGraph(ctx, query, MaxSearchResults, allow)
		if err != nil {
			if ctx.Err() != nil { return ContentContextAssembly{}, ctx.Err() }
			result.Incomplete = true
		} else {
			result.Truncated = result.Truncated || hits.Truncated
			result.Incomplete = result.Incomplete || hits.Incomplete
			for i, hit := range hits.Items {
				if node, ok := approved[hit.Resource.Ref]; ok && node.Resource == hit.Resource {
					rank[hit.Resource.Ref] = i+1
				}
			}
		}
	}
	// The requested seed is first, then direct FTS matches and verified
	// related hits (in SearchGraph order), then depth and canonical URI.
	sort.SliceStable(nodes, func(i,j int) bool {
		x,y := nodes[i],nodes[j]
		if x.Depth == 0 || y.Depth == 0 { return x.Depth < y.Depth }
		a,b := rank[x.Resource.Ref],rank[y.Resource.Ref]
		if a != b {
			if a == 0 { return false }; if b == 0 { return true }; return a < b
		}
		if x.Depth != y.Depth { return x.Depth < y.Depth }
		return x.Resource.Ref.URI() < y.Resource.Ref.URI()
	})
	encode := func(r ContentContext) ([]byte,bool) {
		data, err := json.Marshal(r)
		return data, err == nil && len(data) <= q.MaxBytes && EstimateAIContextTokens(len(data)) <= maxTokens
	}
	if _, ok := encode(result); !ok { return ContentContextAssembly{}, ErrAIContextBudget }
	attempts := 0
	for _, node := range nodes {
		ref := node.Resource.Ref
		if !allow(ref) { result.Incomplete = true; continue }
		if attempts == MaxContentContextSources {
			result.Truncated = true
			break
		}
		attempts++
		g := grants[ref]
		content, err := s.ReadResourceContent(g, g.grant.request, allow)
		if err != nil || !content.Supported {
			result.Incomplete = true
			if ctx.Err() != nil { return ContentContextAssembly{}, ctx.Err() }
			continue
		}
		// If escaped wire bytes do not fit, compact at a rune boundary.
		// A partial excerpt remains explicitly marked as such.
		for {
			trial := result
			trial.Contents = append(result.Contents, content)
			trial.Truncated = trial.Truncated || content.Partial
			if _, ok := encode(trial); ok {
				result = trial
				break
			}
			result.Truncated = true
			if len(content.Text) <= 1 { break }
			small := g.grant.request
			small.MaxBytes = len(content.Text)/2
			var ok bool
			content, ok = protocol.BoundResourceContent(small, content.Text, true)
			if !ok { return ContentContextAssembly{}, ErrInvalid }
		}
	}
	if err := ctx.Err(); err != nil { return ContentContextAssembly{}, err }
	for _, c := range result.Contents {
		if !allow(c.Ref) || !c.ValidFor(grants[c.Ref].grant.request) {
			return ContentContextAssembly{}, ErrAIContextAccess
		}
		live, err := s.Resolve(ctx, c.Ref)
		if err != nil || live != approved[c.Ref].Resource { return ContentContextAssembly{}, ErrUnavailable }
	}
	if ctx.Err() != nil { return ContentContextAssembly{}, ctx.Err() }
	for _, c := range result.Contents {
		if !allow(c.Ref) { return ContentContextAssembly{}, ErrAIContextAccess }
	}
	data, ok := encode(result)
	if !ok { return ContentContextAssembly{}, ErrAIContextBudget }
	return ContentContextAssembly{Result:result,JSON:data,Bytes:len(data),EstimatedTokens:EstimateAIContextTokens(len(data))},nil
}


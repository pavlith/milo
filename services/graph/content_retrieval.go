package graph

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// ContentContext is the exact one-shot native payload. Only separately
// approved, revision-pinned excerpts from the supplied graph may be included.
type ContentContext struct {
	Graph      AIContextResult            `json:"graph"`
	Contents   []protocol.ResourceExcerpt `json:"contents"`
	Truncated  bool                       `json:"truncated"`
	Incomplete bool                       `json:"incomplete"`
}

type ContentContextAssembly struct {
	Result          ContentContext
	JSON            []byte
	Bytes           int
	EstimatedTokens int
}

// NewGraphContentApprovals binds exact revisions from the disclosed graph
// after explicit approval of content for the requested resource scope.
func (a *AIContextAccess) NewGraphContentApprovals(graph AIContextAssembly, query string) (map[protocol.ResourceRef]*ContentApproval, error) {
	if _, err := a.Encode(graph.Result); err != nil {
		return nil, err
	}
	query = strings.Join(searchWords(query), " ")
	dependencies := scopedContentDependencies(graph.Result)
	grants := make(map[protocol.ResourceRef]*ContentApproval)
	for _, node := range graph.Result.Nodes {
		resource := node.Resource
		if resource.Revision == "" {
			continue
		}
		request := protocol.ResourceContentRequest{
			Version: protocol.ResourceContentVersion, Ref: resource.Ref, Revision: resource.Revision,
			MaxBytes: MaxContentExcerptBytes, MaxFragments: protocol.MaxResourceContentFragments,
			Query: query, Dependencies: dependencies[resource.Ref],
		}
		grant, err := NewContentApproval(a.Context(), request, MaxAIContextLifetime)
		if err != nil {
			for _, earlier := range grants {
				earlier.Revoke()
			}
			return nil, err
		}
		grants[resource.Ref] = grant
	}
	return grants, nil
}

func scopedContentDependencies(graph AIContextResult) map[protocol.ResourceRef][]protocol.ResourceContentDependency {
	revisions := make(map[protocol.ResourceRef]string, len(graph.Nodes))
	for _, node := range graph.Nodes {
		revisions[node.Resource.Ref] = node.Resource.Revision
	}
	result := make(map[protocol.ResourceRef][]protocol.ResourceContentDependency)
	// Use only existing outgoing relations between exact approved nodes.
	// The provider decides which of those dependencies actually contribute.
	for _, edge := range graph.Edges {
		revision := revisions[edge.Target]
		if edge.Source.Owner != edge.Target.Owner || revision == "" || revisions[edge.Source] == "" {
			continue
		}
		dependency := protocol.ResourceContentDependency{Ref: edge.Target, Revision: revision}
		if !slices.Contains(result[edge.Source], dependency) {
			result[edge.Source] = append(result[edge.Source], dependency)
		}
	}
	for ref, dependencies := range result {
		sort.Slice(dependencies, func(i, j int) bool {
			return dependencies[i].Ref.URI() < dependencies[j].Ref.URI()
		})
		result[ref] = dependencies[:min(len(dependencies), protocol.MaxResourceContentDependencies)]
	}
	return result
}

// AssembleContentContext combines scoped FTS ranking, live excerpt matches
// and verified traversal depth. Search snippets never enter the context.
// Explicit content approvals, not a metadata grant, authorize each read.
func (s *Service) AssembleContentContext(access *AIContextAccess, graph AIContextAssembly, query string, grants map[protocol.ResourceRef]*ContentApproval, maxTokens int) (ContentContextAssembly, error) {
	if access == nil || !access.grant.active() || !access.grant.used.Load() ||
		maxTokens < 1 || maxTokens > MaxAIContextEstimatedTokens || len(grants) > MaxAIContextNodes {
		return ContentContextAssembly{}, ErrAIContextAccess
	}
	q := access.grant.request
	if _, err := access.Encode(graph.Result); err != nil {
		return ContentContextAssembly{}, err
	}
	nodes := append([]GraphNode(nil), graph.Result.Nodes...)
	dependencies := scopedContentDependencies(graph.Result)
	approved := make(map[protocol.ResourceRef]GraphNode)
	scope := make([]protocol.ResourceRef, 0, len(grants))
	for _, node := range nodes {
		ref := node.Resource.Ref
		g := grants[ref]
		if g == nil {
			continue
		}
		if g.grant == nil || g.Context().Err() != nil ||
			g.grant.request.Ref != ref || g.grant.request.Revision != node.Resource.Revision ||
			g.grant.request.MaxBytes > MaxContentExcerptBytes ||
			(g.grant.request.MaxFragments > 0 && g.grant.request.Query != strings.Join(searchWords(query), " ")) {
			return ContentContextAssembly{}, ErrAIContextAccess
		}
		for _, dependency := range g.grant.request.Dependencies {
			if grants[dependency.Ref] == nil || !slices.Contains(dependencies[ref], dependency) {
				return ContentContextAssembly{}, ErrAIContextAccess
			}
		}
		approved[ref] = node
		scope = append(scope, ref)
	}
	if len(approved) != len(grants) {
		return ContentContextAssembly{}, ErrAIContextAccess
	}
	if !access.grant.contentAssembled.CompareAndSwap(false, true) {
		return ContentContextAssembly{}, ErrAIContextAccess
	}
	allow := func(ref protocol.ResourceRef) bool {
		_, ok := approved[ref]
		return ok && access.Allows(ref, AIContextMetadata) && grants[ref].Context().Err() == nil
	}
	ctx := access.retrievalContext()
	result := ContentContext{Graph: graph.Result, Contents: []protocol.ResourceExcerpt{}, Truncated: graph.Result.Truncated, Incomplete: graph.Result.Incomplete || len(approved) != len(nodes)}
	rank := map[protocol.ResourceRef]int{}
	if query != "" && len(approved) != 0 {
		hits, err := s.searchFullText(ctx, query, MaxSearchResults, scope, allow)
		if err != nil {
			if ctx.Err() != nil {
				return ContentContextAssembly{}, ctx.Err()
			}
			result.Incomplete = true
		} else {
			for i, hit := range hits.Items {
				if node, ok := approved[hit.Resource.Ref]; ok && node.Resource == hit.Resource {
					rank[hit.Resource.Ref] = i + 1
				}
			}
		}
	}
	related := make(map[protocol.ResourceRef]int)
	for _, edge := range graph.Result.Edges {
		if edge.Source == q.Seed {
			related[edge.Target] += 2
		}
		if edge.Target == q.Seed {
			related[edge.Source]++
		}
	}
	query = strings.TrimSpace(query)
	// Rank the seed, exact titles and live FTS matches first. Verified
	// graph distance and direct relation evidence break further ties.
	sort.SliceStable(nodes, func(i, j int) bool {
		x, y := nodes[i], nodes[j]
		if x.Depth == 0 || y.Depth == 0 {
			return x.Depth < y.Depth
		}
		xExact := strings.EqualFold(x.Resource.Title, query)
		yExact := strings.EqualFold(y.Resource.Title, query)
		if xExact != yExact {
			return xExact
		}
		a, b := rank[x.Resource.Ref], rank[y.Resource.Ref]
		if a != b {
			if a == 0 {
				return false
			}
			if b == 0 {
				return true
			}
			return a < b
		}
		if x.Depth != y.Depth {
			return x.Depth < y.Depth
		}
		if a, b := related[x.Resource.Ref], related[y.Resource.Ref]; a != b {
			return a > b
		}
		aType, bType := x.Resource.Ref.Type == q.Seed.Type, y.Resource.Ref.Type == q.Seed.Type
		if aType != bType {
			return aType
		}
		return x.Resource.Ref.URI() < y.Resource.Ref.URI()
	})
	// Reserve the limited read budget for different owners before reading
	// additional resources from one owner. The seed retains first place.
	preferred := make([]GraphNode, 0, len(nodes))
	repeated := make([]GraphNode, 0, len(nodes))
	owners := make(map[string]bool)
	for _, node := range nodes {
		ref := node.Resource.Ref
		if !allow(ref) {
			continue
		}
		if owners[ref.Owner] {
			repeated = append(repeated, node)
		} else {
			preferred = append(preferred, node)
			owners[ref.Owner] = true
		}
	}
	nodes = append(preferred, repeated...)
	encode := func(r ContentContext) ([]byte, bool) {
		data, err := json.Marshal(r)
		return data, err == nil && len(data) <= q.MaxBytes && EstimateAIContextTokens(len(data)) <= maxTokens
	}
	if _, ok := encode(result); !ok {
		return ContentContextAssembly{}, ErrAIContextBudget
	}
	excerpts := make([]protocol.ResourceExcerpt, 0, MaxContentContextSources*protocol.MaxResourceContentFragments)
	attempts := 0
	for _, node := range nodes {
		ref := node.Resource.Ref
		if !allow(ref) {
			result.Incomplete = true
			continue
		}
		if attempts == MaxContentContextSources {
			result.Truncated = true
			break
		}
		attempts++
		g := grants[ref]
		content, err := s.readResourceContent(ctx, g, g.grant.request, allow)
		if err != nil || !content.Supported {
			result.Incomplete = true
			if ctx.Err() != nil {
				return ContentContextAssembly{}, ctx.Err()
			}
			continue
		}
		for _, fragment := range content.Fragments {
			if fragment.Text != "" {
				excerpts = append(excerpts, protocol.ResourceExcerpt{
					Version: content.Version, Ref: content.Ref, Revision: content.Revision,
					Supported: true, ResourceFragment: fragment,
				})
			}
		}
	}
	queryTerms := make(map[string]bool)
	for _, word := range searchWords(strings.ToLower(query)) {
		queryTerms[word] = true
	}
	type fragmentKey struct { ref protocol.ResourceRef; id string }
	fragmentMatches := make(map[fragmentKey]int, len(excerpts))
	for _, content := range excerpts {
		matches := make(map[string]bool)
		for _, word := range searchWords(strings.ToLower(content.Text)) {
			if queryTerms[word] {
				matches[word] = true
			}
		}
		score := len(matches)
		for _, word := range searchWords(strings.ToLower(content.Heading)) {
			if queryTerms[word] { score++ }
		}
		fragmentMatches[fragmentKey{content.Ref,content.FragmentID}] = score
	}
	sort.SliceStable(excerpts, func(i, j int) bool {
		x, y := excerpts[i], excerpts[j]
		if (x.Ref == q.Seed) != (y.Ref == q.Seed) { return x.Ref == q.Seed }
		return fragmentMatches[fragmentKey{x.Ref,x.FragmentID}] > fragmentMatches[fragmentKey{y.Ref,y.FragmentID}]
	})
	// Admit one passage per resource before a second passage from the same
	// resource. Keep ranking deterministic and preserve the seed's priority.
	var first, rest []protocol.ResourceExcerpt
	sources := map[protocol.ResourceRef]bool{}
	for _, excerpt := range excerpts {
		if sources[excerpt.Ref] { rest = append(rest,excerpt) } else {
			first = append(first,excerpt)
			sources[excerpt.Ref] = true
		}
	}
	excerpts = append(first,rest...)
	// The same persistent block can be disclosed as a document passage
	// and as its independently approved resource. Only a verified contains
	// edge in the supplied graph establishes this shared identity.
	blockIdentities := make(map[fragmentKey]string)
	for _, edge := range graph.Result.Edges {
		parent, parentOK := approved[edge.Source]
		child, childOK := approved[edge.Target]
		if edge.Kind != "contains" || !parentOK || !childOK || edge.Source.Owner != edge.Target.Owner ||
			parent.Resource.Revision != child.Resource.Revision { continue }
		identity := edge.Target.URI() + "@" + child.Resource.Revision
		blockIdentities[fragmentKey{edge.Source,edge.Target.ID}] = identity
		blockIdentities[fragmentKey{edge.Target,edge.Target.ID}] = identity
	}
    // A composite parent revision may differ from its block. An explicitly
    // approved dependency and a verified contains edge pin that shared passage.
    for _,excerpt:=range excerpts {
        for _,dependency:=range excerpt.Dependencies {
            child,ok:=approved[dependency.Ref]
            if !ok||dependency.Ref.Type!="block"||dependency.Ref.ID!=excerpt.FragmentID||child.Resource.Revision!=dependency.Revision {continue}
            for _,edge:=range graph.Result.Edges {
                if edge.Kind=="contains"&&edge.Source==excerpt.Ref&&edge.Target==dependency.Ref {
                    identity:=dependency.Ref.URI()+"@"+dependency.Revision
                    blockIdentities[fragmentKey{excerpt.Ref,excerpt.FragmentID}]=identity
                    blockIdentities[fragmentKey{dependency.Ref,dependency.Ref.ID}]=identity
                    break
                }
            }
        }
    }
	seen := make(map[string]bool)
	seenIdentity := make(map[string]bool)
	for _, content := range excerpts {
		if len(result.Contents) >= MaxContentContextFragments { result.Truncated = true; break }
		key := strings.Join(strings.Fields(content.Text), " ")
		identity := blockIdentities[fragmentKey{content.Ref,content.FragmentID}]
		if key == "" || seen[key] || (identity != "" && seenIdentity[identity]) {
			continue
		}
		g := grants[content.Ref]
		// If escaped wire bytes do not fit, compact at a rune boundary.
		// A partial excerpt remains explicitly marked as such.
		for {
			visible := strings.Join(strings.Fields(content.Text), " ")
			if visible == "" || seen[visible] {
				break
			}
			trial := result
			trial.Contents = append(result.Contents, content)
			trial.Truncated = trial.Truncated || content.Partial
			if _, ok := encode(trial); ok {
				result = trial
				seen[key] = true
				seen[visible] = true
				if identity != "" { seenIdentity[identity] = true }
				break
			}
			result.Truncated = true
			// A second cut could remove only part of a derived value or
			// invalidate its provider-reported dependency provenance.
			if len(content.Text) <= 1 || len(content.Dependencies) != 0 {
				break
			}
			small := g.grant.request
			small.MaxBytes = len(content.Text) / 2
			shortened, ok := protocol.BoundResourceFragment(small, content.FragmentID, content.Text, true)
			if !ok {
				return ContentContextAssembly{}, ErrInvalid
			}
			// Preserve the original passage address and structural metadata.
			content.Text, content.Partial = shortened.Text, true
			if content.Text == "" {
				break
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return ContentContextAssembly{}, err
	}
	for _, c := range result.Contents {
		if !allow(c.Ref) || !c.ValidFor(grants[c.Ref].grant.request) {
			return ContentContextAssembly{}, ErrAIContextAccess
		}
	}
	// Content calls can outlive a provider activation or metadata revision.
	// Recheck every disclosed node, including ones with no selected excerpt.
	for _, node := range result.Graph.Nodes {
		ref := node.Resource.Ref
		if !access.Allows(ref, AIContextMetadata) {
			return ContentContextAssembly{}, ErrAIContextAccess
		}
		live, err := s.Resolve(verificationContext(ctx), ref)
		if err != nil || live != node.Resource {
			return ContentContextAssembly{}, ErrUnavailable
		}
	}
	if ctx.Err() != nil {
		return ContentContextAssembly{}, ctx.Err()
	}
	for _, c := range result.Contents {
		if !allow(c.Ref) {
			return ContentContextAssembly{}, ErrAIContextAccess
		}
		for _, dependency := range c.Dependencies {
			if !allow(dependency.Ref) {
				return ContentContextAssembly{}, ErrAIContextAccess
			}
		}
	}
	if contextProviderBudgetExhausted(ctx) { result.Truncated, result.Incomplete = true,true }
	data, ok := encode(result)
	if !ok {
		return ContentContextAssembly{}, ErrAIContextBudget
	}
	return ContentContextAssembly{Result: result, JSON: data, Bytes: len(data), EstimatedTokens: EstimateAIContextTokens(len(data))}, nil
}

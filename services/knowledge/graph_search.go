package knowledge

import (
	"context"
	"sort"
	"time"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	graphSearchSeeds = 3
	graphSearchNodes = 8
	graphSearchEdges = 12
	graphSearchTimeout = 3 * time.Second
)

// SearchProvenance identifies a real directed edge incident to a direct
// text match. Related hits have no indexed content snippet.
type SearchProvenance struct {
	Seed protocol.ResourceRef `json:"seed"`
	Edge Relation `json:"edge"`
}

// SearchGraph is opt-in local retrieval, not an AI content authorization.
// Preserve FTS ordering; append one-hop neighbors of the first three hits.
// All graph work uses one shared time budget and the existing live checks.
func (s *Service) SearchGraph(parent context.Context, query string, limit int, authorize func(protocol.ResourceRef) bool) (SearchResult,error) {
	result,err:=s.SearchFullText(parent,query,limit,authorize)
	if err!=nil{return SearchResult{},err}
	if len(result.Items)==0{return result,nil}
	if len(result.Items)==limit {
		result.Truncated=true
		return result,nil
	}
	ctx,cancel:=context.WithTimeout(parent,graphSearchTimeout)
	defer cancel()
	seeds:=append([]SearchHit(nil),result.Items...)
	seen:=map[protocol.ResourceRef]Resource{}
	for _,hit:=range seeds{seen[hit.Resource.Ref]=hit.Resource}
	if len(seeds)>graphSearchSeeds{result.Truncated=true;seeds=seeds[:graphSearchSeeds]}
	for _,seed:=range seeds{
		if ctx.Err()!=nil{result.Truncated=true;break}
		if !authorize(seed.Resource.Ref){result.Incomplete=true;continue}
		graph,err:=s.Graph(ctx,GraphRequest{Seed:seed.Resource.Ref,Depth:1,Direction:Both,MaxNodes:graphSearchNodes,MaxEdges:graphSearchEdges},authorize)
		if err!=nil{
			result.Incomplete=true
			if ctx.Err()!=nil{result.Truncated=true;break}
			continue
		}
		result.Incomplete=result.Incomplete||graph.Incomplete
		result.Truncated=result.Truncated||graph.Truncated
		if len(graph.Nodes)==0||graph.Nodes[0].Resource!=seed.Resource{result.Incomplete=true;continue}
		// Choose a deterministic real incident edge when several predicates
		// connect the same pair. Keep the highest ranked direct seed.
		sort.Slice(graph.Edges,func(i,j int)bool{
			a,b:=graph.Edges[i],graph.Edges[j]
			if a.Source!=b.Source{return a.Source.URI()<b.Source.URI()}
			if a.Target!=b.Target{return a.Target.URI()<b.Target.URI()}
			return a.Kind<b.Kind
		})
		via:=map[protocol.ResourceRef]Relation{}
		for _,edge:=range graph.Edges{
			var neighbor protocol.ResourceRef
			if edge.Source==seed.Resource.Ref{neighbor=edge.Target}else if edge.Target==seed.Resource.Ref{neighbor=edge.Source}else{continue}
			if _,ok:=via[neighbor];!ok{via[neighbor]=edge}
		}
		sort.Slice(graph.Nodes,func(i,j int)bool{return graph.Nodes[i].Resource.Ref.URI()<graph.Nodes[j].Resource.Ref.URI()})
		for _,node:=range graph.Nodes{
			resource:=node.Resource
			edge,ok:=via[resource.Ref]
			if !ok||node.Depth!=1{continue}
			if previous,exists:=seen[resource.Ref];exists{
				if previous!=resource{result.Incomplete=true}
				continue
			}
			if !authorize(seed.Resource.Ref)||!authorize(resource.Ref){result.Incomplete=true;continue}
			if len(result.Items)>=limit{result.Truncated=true;break}
			seen[resource.Ref]=resource
			result.Items=append(result.Items,SearchHit{Resource:resource,Match:"relation",Via:&SearchProvenance{Seed:seed.Resource.Ref,Edge:edge}})
		}
	}
	if err:=parent.Err();err!=nil{return SearchResult{},err}
	if ctx.Err()!=nil{result.Truncated=true}
	// A caller policy can change during traversal. Never retain a related
	// result after its originating direct hit has been removed.
	allowedSeeds:=map[protocol.ResourceRef]bool{}
	items:=make([]SearchHit,0,len(result.Items))
	for _,hit:=range result.Items{
		if !authorize(hit.Resource.Ref)||(hit.Via!=nil&&!allowedSeeds[hit.Via.Seed]){
			result.Incomplete=true
			continue
		}
		if hit.Via==nil{allowedSeeds[hit.Resource.Ref]=true}
		items=append(items,hit)
	}
	result.Items=items
	return result,nil
}

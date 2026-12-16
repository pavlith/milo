package knowledge

import (
	"os"
	"regexp"
	"strconv"
	"testing"
)

func TestWorkbenchContextLimits(t *testing.T) {
	files := []struct {
		path   string
		limits map[string]int
	}{
		{"agent/context-budget.ts", map[string]int{
			"bytes": AgentContextMaxBytes, "estimatedTokens": AgentContextMaxTokens,
			"resources": AgentContextMaxResources, "relations": AgentContextMaxRelations, "depth": AgentContextMaxDepth,
			"fragments": MaxContentContextFragments, "contentSources": MaxContentContextSources,
			"excerptBytes": MaxContentExcerptBytes, "providerCalls": MaxContextProviderCalls,
			"retrievalMillis": int(MaxContextRetrievalTime.Milliseconds()),
			"bytesPerToken":   AIContextBytesPerToken, "tokenOverhead": AIContextTokenOverhead,
		}},
		{"knowledge/ai-context.ts", map[string]int{
			"aiContextVersion": AIContextVersion, "depth": MaxAIContextDepth, "nodes": MaxAIContextNodes,
			"edges": MaxAIContextEdges, "minBytes": MinAIContextBytes, "bytes": MaxAIContextBytes,
		}},
	}
	for _, file := range files {
		raw, err := os.ReadFile("../../frontend/src/lib/modules/" + file.path)
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range file.limits {
			pattern := regexp.MustCompile(`\b` + name + `\s*[:=]\s*([0-9]+)\b`)
			got := pattern.FindSubmatch(raw)
			if got == nil || string(got[1]) != strconv.Itoa(want) {
				t.Errorf("%s: %s must match the Go limit %d", file.path, name, want)
			}
		}
	}
}

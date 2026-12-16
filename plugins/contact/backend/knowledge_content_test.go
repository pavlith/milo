package backend

import (
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestKnowledgeContactContent(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, t.TempDir())
	must(t, err)
	defer store.Close()
	org := Contact{ID: newID(), Kind: Organization, Name: "Private organization"}
	must(t, store.Save(ctx, org))
	person := Contact{ID: newID(), Kind: Person, Name: "Анна", Organization: org.ID, JobTitle: "Engineer",
		Notes: "Planning lead", Address: "Private address", Birthday: "1990-01-02",
		Channels: []ContactChannel{{Kind: "email", Value: "private@example.invalid"}}}
	must(t, store.Save(ctx, person))
	request := protocol.ResourceContentRequest{Version: protocol.ResourceContentVersion,
		Ref: protocol.ResourceRef{Owner: ID, Type: "contact", ID: person.ID}, Revision: "1", MaxBytes: 1024}
	input, err := json.Marshal(request)
	must(t, err)
	reply, err := knowledgeContent(store, ctx, input)
	must(t, err)
	var content protocol.ResourceContent
	must(t, protocol.Decode(reply.Value, &content))
	if !content.ValidFor(request) || content.Fragments[0].FragmentID != "contact" || content.Fragments[0].Partial ||
		content.Fragments[0].Text != "name: Анна\nrole: Engineer\nnotes:\nPlanning lead" {
		t.Fatalf("unexpected contact content: %+v", content)
	}
	other := Contact{ID: newID(), Kind: Person, Name: "Destination"}
	must(t, store.Save(ctx, other))
	must(t, store.Merge(ctx, EntryRef{other.ID, 1}, EntryRef{person.ID, 1}))
	if _, err := knowledgeContent(store, ctx, input); err == nil {
		t.Fatal("content retrieval followed a merged contact alias")
	}
}

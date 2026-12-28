package backend

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestKnowledgeRollupsRequireAllCurrentDependencies(t *testing.T) {
	ctx := t.Context()
	store, err := openTest(t,ctx,t.TempDir())
	must(t, err)
	defer store.Close()

	id := func(digit string) string { return strings.Repeat(digit, 32) }
	source, target := Ref{ID: id("a")}, Ref{ID: id("b")}
	must(t, store.SaveCollection(ctx, CollectionSaveRequest{Ref: source, Title: "Project"}))
	must(t, store.SaveCollection(ctx, CollectionSaveRequest{Ref: target, Title: "Tasks"}))
	source.Revision, target.Revision = 1, 1
	property, relation, rollup := id("c"), id("d"), id("e")
	private, privateRollup := id("f"), id("0")
	row, first, second := id("1"), id("2"), id("3")
	must(t, store.SaveProperty(ctx, PropertySaveRequest{Ref: target, PropertyID: property, Name: "Hours", Kind: "number", Create: true}))
	target.Revision++
	must(t, store.SaveProperty(ctx, PropertySaveRequest{Ref: target, PropertyID: private, Name: "Related contact", Kind: "reference", Create: true}))
	target.Revision++
	must(t, store.SaveRecord(ctx, RecordSaveRequest{Ref: source, RecordID: row, Title: "Project row"}))
	source.Revision++
	for i, record := range []string{first, second} {
		must(t, store.SaveRecord(ctx, RecordSaveRequest{Ref: target, RecordID: record, Title: record,
			Changes: []CellChange{
				{PropertyID: property, Value: json.RawMessage(strconv.Itoa(i + 10))},
				{PropertyID: private, Value: json.RawMessage(`"milo://pavlith.contact/contact/hidden-contact"`)},
			},
		}))
		target.Revision++
	}
	must(t, store.SaveRelation(ctx, RelationSaveRequest{Ref: source, RelationID: relation, Name: "Related work", TargetCollectionID: target.ID, Cardinality: "many"}))
	source.Revision++
	must(t, store.SaveRelationLinks(ctx, RelationLinksWrite{
		RelationLinksRequest: RelationLinksRequest{Ref: source, RelationID: relation, RecordID: row},
		RecordRevision:       1, TargetIDs: []string{first, second},
	}))
	source.Revision++
	must(t, store.SaveRollup(ctx, RollupSaveRequest{Ref: source, Rollup: CollectionRollup{
		Ref: Ref{ID: rollup}, Name: "Total hours", RelationID: relation, PropertyID: property, Operation: "sum",
	}}))
	source.Revision++
	must(t, store.SaveRollup(ctx, RollupSaveRequest{Ref: source, Rollup: CollectionRollup{
		Ref: Ref{ID: privateRollup}, Name: "Unique related contacts", RelationID: relation, PropertyID: private, Operation: "count_unique",
	}}))
	source.Revision++

	// Collection content includes its own schema but never the related rows,
	// target collection identity or computed record values.
	schemaReq := protocol.ResourceContentRequest{
		Version: protocol.ResourceContentVersion, Ref: protocol.ResourceRef{Owner: ID, Type: "collection", ID: source.ID},
		Revision: strconv.Itoa(source.Revision), MaxBytes: 1024,
	}
	schemaRaw, err := json.Marshal(schemaReq)
	must(t, err)
	schemaResult, err := store.KnowledgeContent(ctx, schemaRaw)
	must(t, err)
	var schema protocol.ResourceContent
	must(t, protocol.Decode(schemaResult.Value, &schema))
	if !schema.ValidFor(schemaReq) || !schema.Fragments[0].Partial ||
		!strings.Contains(schema.Fragments[0].Text, "Related work (relation many)") ||
		!strings.Contains(schema.Fragments[0].Text, "Total hours (rollup sum)") ||
		strings.Contains(schema.Fragments[0].Text, target.ID) || strings.Contains(schema.Fragments[0].Text, "Project row") ||
		strings.Contains(schema.Fragments[0].Text, "hidden-contact") {
		t.Fatalf("unexpected collection schema: %+v", schema)
	}

	dependency := func(record string) protocol.ResourceContentDependency {
		return protocol.ResourceContentDependency{
			Ref: protocol.ResourceRef{Owner: ID, Type: "record", ID: record}, Revision: strconv.Itoa(target.Revision) + ":p3",
		}
	}
	read := func(budget int, deps ...protocol.ResourceContentDependency) protocol.ResourceContent {
		t.Helper()
		req := protocol.ResourceContentRequest{
			Version: protocol.ResourceContentVersion, Ref: protocol.ResourceRef{Owner: ID, Type: "record", ID: row},
			Revision: strconv.Itoa(source.Revision) + ":p3", MaxBytes: budget, Dependencies: deps,
		}
		raw, err := json.Marshal(req)
		must(t, err)
		res, err := store.KnowledgeContent(ctx, raw)
		must(t, err)
		var got protocol.ResourceContent
		must(t, protocol.Decode(res.Value, &got))
		if !got.ValidFor(req) || !got.Supported {
			t.Fatalf("invalid record projection: %+v", got)
		}
		return got
	}
	base := "Project row\nCollection: Project (milo://pavlith.document/collection/"+source.ID+")\nRecord revision: 2\nCollection revision: "+strconv.Itoa(source.Revision)
 checkOmitted := func(got protocol.ResourceContent,budget ...int) {
		t.Helper()
		expected:=base
        if len(budget)>0 {expected=strings.TrimSpace(base[:budget[0]])}
        if got.Fragments[0].Text!=expected || len(got.Fragments[0].Dependencies) != 0 || !got.Fragments[0].Partial {
			t.Fatalf("unauthorized or unbudgeted rollup was included: %+v", got)
		}
	}
	a, b := dependency(first), dependency(second)
	checkOmitted(read(256))
	checkOmitted(read(256, a))
	checkOmitted(read(24, a, b),24)
	got := read(256, a, b)
	if got.Fragments[0].Text!=base+"\nTotal hours (rollup sum): 21" || len(got.Fragments[0].Dependencies) != 2 || got.Fragments[0].Dependencies[0] != a || got.Fragments[0].Dependencies[1] != b {
		t.Fatalf("approved rollup or provenance missing: %+v", got)
	}

	// Editing a dependency in another collection leaves the source revision
	// unchanged. The old approvals must still fail closed.
	must(t, store.SaveRecord(ctx, RecordSaveRequest{Ref: target, RecordID: second, RecordRevision: 1, Title: second,
		Changes: []CellChange{{PropertyID: property, Value: json.RawMessage("50")}},
	}))
	target.Revision++
	checkOmitted(read(256, a, b))
	checkOmitted(read(256, dependency(first), b))
	got = read(256, dependency(first), dependency(second))
	if !strings.HasSuffix(got.Fragments[0].Text, "rollup sum): 60") {
		t.Fatalf("new approvals did not produce current rollup: %+v", got)
	}
}

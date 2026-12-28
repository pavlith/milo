package backend

import (
	"encoding/json"
	"github.com/pavlith/milo/sdk/go/protocol"
	"testing"
)

func TestEventReferencesRespectVisibility(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.SaveCalendar(ctx, Calendar{ID: "work", Name: "Work", Color: "#2563eb"}); err != nil {
		t.Fatal(err)
	}
	for _, visibility := range []string{"private", "confidential", "public", "default"} {
		e := Event{ID: visibility, Title: "Встреча", CalendarID: "work", Visibility: visibility, Description: "Private notes", Start: 1767225600, End: 1767229200, Timezone: "UTC"}
		if err := s.SaveEvent(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	result, err := searchEvents(s, ctx, []byte(`{"search":"встреча"}`))
	if err != nil || string(result.Value) != `[{"id":"public","name":"Встреча"}]` {
		t.Fatal(string(result.Value), err)
	}
	ref := protocol.ResourceRef{Owner: ID, Type: "event", ID: "public"}
	raw, _ := json.Marshal(ref)
	result, err = resolveEvent(s, ctx, raw)
	var lookup protocol.ResourceLookup
	if err != nil || json.Unmarshal(result.Value, &lookup) != nil || !lookup.ValidFor(ref) || lookup.Resource == nil {
		t.Fatal(err, lookup)
	}
	result, err = openEvent(s, ctx, []byte(`{"id":"public"}`))
	if err != nil || result.Action.Args["resource"] != "event:public" {
		t.Fatal(result, err)
	}
	if _, err := openEvent(s, ctx, []byte(`{"id":"private"}`)); err == nil {
		t.Fatal("opened private event")
	}
	ref.Owner = "other.owner"
	if _, err := eventLookup(s, ctx, ref); err == nil {
		t.Fatal("accepted foreign owner")
	}
}

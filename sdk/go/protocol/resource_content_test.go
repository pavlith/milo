package protocol

import (
	"slices"
	"testing"
)

func TestResourceContentContract(t *testing.T) {
	q := ResourceContentRequest{Version: 1, Ref: ResourceRef{Owner: "example.docs", Type: "block", ID: "1"}, Revision: "r1", MaxBytes: 4}
	r, ok := BoundResourceContent(q, "body", "界界", false)
	if !ok || len(r.Fragments) != 1 || r.Fragments[0].Text != "界" || !r.Fragments[0].Partial || r.Fragments[0].FragmentID != "body" || r.Fragments[0].Kind != "text" {
		t.Fatalf("bound: %+v", r)
	}
	for _, change := range []func(*ResourceContent){
		func(r *ResourceContent) { r.Ref.ID = "2" },
		func(r *ResourceContent) { r.Revision = "r2" },
		func(r *ResourceContent) { r.Fragments[0].Text = "12345" },
		func(r *ResourceContent) { r.Fragments[0].Text = "\x00" },
		func(r *ResourceContent) { r.Fragments[0].FragmentID = "" },
		func(r *ResourceContent) { r.Fragments[0].FragmentID = "body#another" },
		func(r *ResourceContent) { r.Fragments[0].Kind = "html" },
		func(r *ResourceContent) { r.Supported = false },
		func(r *ResourceContent) { r.Fragments = nil },
		func(r *ResourceContent) { r.Fragments = []ResourceFragment{} },
	} {
		bad := r
		bad.Fragments = slices.Clone(r.Fragments)
		change(&bad)
		if bad.ValidFor(q) {
			t.Fatalf("accepted: %+v", bad)
		}
	}
	unavailable := ResourceContent{Version: q.Version, Ref: q.Ref, Revision: q.Revision, Fragments: []ResourceFragment{}}
	if !unavailable.ValidFor(q) {
		t.Fatal("explicit unsupported response rejected")
	}
	unavailable.Fragments = nil
	if unavailable.ValidFor(q) {
		t.Fatal("missing fragments accepted")
	}
	q.Revision = ""
	if q.Valid() {
		t.Fatal("unversioned content accepted")
	}
}

func TestResourceContentDependencySubset(t *testing.T) {
	source := ResourceRef{Owner: "example.docs", Type: "record", ID: "first"}
	target := ResourceRef{Owner: source.Owner, Type: source.Type, ID: "second"}
	dependency := ResourceContentDependency{Ref: target, Revision: "r2"}
	q := ResourceContentRequest{Version: ResourceContentVersion, Ref: source, Revision: "r1", MaxBytes: 64,
		Dependencies: []ResourceContentDependency{dependency}}
	r, ok := BoundResourceContent(q, "body", "rollup", false)
	if !ok {
		t.Fatal("valid authorization rejected")
	}
	r.Fragments[0].Dependencies = []ResourceContentDependency{dependency}
	if !r.ValidFor(q) {
		t.Fatal("exact dependency rejected")
	}
	broadened := r
	broadened.Fragments = slices.Clone(r.Fragments)
	broadened.Fragments[0].Dependencies = []ResourceContentDependency{{Ref: target, Revision: "r3"}}
	if broadened.ValidFor(q) {
		t.Fatal("unapproved dependency revision accepted")
	}
	for _, invalid := range [][]ResourceContentDependency{
		{{Ref: source, Revision: "r1"}},
		{{Ref: ResourceRef{Owner: "other.docs", Type: target.Type, ID: target.ID}, Revision: "r2"}},
		{{Ref: target}},
		{dependency, dependency},
	} {
		q.Dependencies = invalid
		if q.Valid() {
			t.Fatalf("invalid dependency approved: %+v", invalid)
		}
	}
}

func TestResourceContentMultiplePassages(t *testing.T) {
	q := ResourceContentRequest{Version: ResourceContentVersion, Ref: ResourceRef{Owner: "example.docs", Type: "document", ID: "a"}, Revision: "r1", MaxBytes: 8, MaxFragments: 2, Query: "Итог"}
	first, _ := BoundResourceContent(q, "block-a", "one", false)
	second, _ := BoundResourceFragment(q, "block-b", "界", false)
	position := 2
	second.Position = &position
	first.Fragments = append(first.Fragments, second)
	if !first.ValidFor(q) || len(first.Fragments) != 2 {
		t.Fatal("valid passages rejected")
	}
	for _, edit := range []func(*ResourceContent){
		func(r *ResourceContent) { r.Revision = "old" },
		func(r *ResourceContent) { r.Fragments[1].FragmentID = r.Fragments[0].FragmentID },
		func(r *ResourceContent) { r.Fragments[1].Text = "123456" },
		func(r *ResourceContent) { r.Supported = false },
		func(r *ResourceContent) { negative := -1; r.Fragments[1].Position = &negative },
	} {
		bad := first
		bad.Fragments = slices.Clone(first.Fragments)
		edit(&bad)
		if bad.ValidFor(q) {
			t.Fatalf("invalid passages accepted: %+v", bad)
		}
	}
	excerpt := ResourceExcerpt{Version: q.Version, Ref: q.Ref, Revision: q.Revision, Supported: true, ResourceFragment: second}
	if !excerpt.ValidFor(q) {
		t.Fatal("exact excerpt rejected")
	}
	excerpt.Revision = "old"
	if excerpt.ValidFor(q) {
		t.Fatal("stale excerpt accepted")
	}
	q.MaxFragments = 1
	if first.ValidFor(q) {
		t.Fatal("fragment count exceeded")
	}
}

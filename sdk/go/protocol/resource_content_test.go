package protocol

import "testing"

func TestResourceContentContract(t *testing.T) {
	q := ResourceContentRequest{Version: 1, Ref: ResourceRef{Owner: "example.docs", Type: "block", ID: "1"}, Revision: "r1", MaxBytes: 4}
	r, ok := BoundResourceContent(q, "界界", false)
	if !ok || r.Text != "界" || !r.Partial || r.FragmentID != "body" || r.Kind != "text" {
		t.Fatalf("bound: %+v", r)
	}
	named, ok := BoundResourceFragment(q, "heading-1", "界界", false)
	if !ok || named.FragmentID != "heading-1" || !named.ValidFor(q) {
		t.Fatalf("bound named fragment: %+v", named)
	}
	for _, change := range []func(*ResourceContent){
		func(r *ResourceContent) { r.Ref.ID = "2" },
		func(r *ResourceContent) { r.Revision = "r2" },
		func(r *ResourceContent) { r.Text = "12345" },
		func(r *ResourceContent) { r.Text = "\x00" },
		func(r *ResourceContent) { r.FragmentID = "" },
		func(r *ResourceContent) { r.FragmentID = "body#another" },
		func(r *ResourceContent) { r.Kind = "html" },
		func(r *ResourceContent) { r.Supported = false },
	} {
		bad := r
		change(&bad)
		if bad.ValidFor(q) {
			t.Fatalf("accepted: %+v", bad)
		}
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
	r, ok := BoundResourceContent(q, "rollup", false)
	if !ok {
		t.Fatal("valid authorization rejected")
	}
	r.Dependencies = []ResourceContentDependency{dependency}
	if !r.ValidFor(q) {
		t.Fatal("exact dependency rejected")
	}
	broadened := r
	broadened.Dependencies = []ResourceContentDependency{{Ref: target, Revision: "r3"}}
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

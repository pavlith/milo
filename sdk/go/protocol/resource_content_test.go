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

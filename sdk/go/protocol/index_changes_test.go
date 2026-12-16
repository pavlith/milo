package protocol

import "testing"

func TestIndexChangesPageValidation(t *testing.T) {
	epoch:="0123456789abcdef0123456789abcdef"
	req:=IndexChangesRequest{Epoch:epoch,After:2}
	ref:=ResourceRef{Owner:"example.notes",Type:"document",ID:"one"}
	page:=IndexChangesPage{Epoch:epoch,Items:[]IndexChange{{Sequence:3,Ref:ref}}}
	if !page.ValidFor(ref.Owner,req){t.Fatal("valid page rejected")}
	if page.ValidFor("example.other",req){t.Fatal("foreign owner accepted")}
	page.Items[0].Sequence=2
	if page.ValidFor(ref.Owner,req){t.Fatal("non-progress accepted")}
	page.Items[0].Sequence=1
	page.Epoch="1123456789abcdef0123456789abcdef"
	if !page.ValidFor(ref.Owner,req){t.Fatal("new generation rejected")}
	page.Items=append(page.Items,IndexChange{Sequence:2,Ref:ref})
	if page.ValidFor(ref.Owner,req){t.Fatal("duplicate reference accepted")}
}

package backend

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestCardDAVPullConflictAndMissing(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	account := cardDAVAccount{Endpoint:"https://example.test/book/", Username:"me"}
	record := cardDAVRecord{UID:"remote", Href:account.Endpoint+"one.vcf", ETag:"\"1\"", Contact:Contact{ID:newID(),Kind:Person,Name:"First"}}
	result,err:=s.applyCardDAV(ctx,account,[]cardDAVRecord{record})
	must(t,err)
	if result.Added!=1 { t.Fatal(result) }
	result,err=s.applyCardDAV(ctx,account,[]cardDAVRecord{record})
	must(t,err)
	if result.Added!=0 || result.Updated!=0 { t.Fatal(result) }
	record.ETag="\"2\""
	record.Contact.Name="Remote change"
	result,err=s.applyCardDAV(ctx,account,[]cardDAVRecord{record})
	must(t,err)
	if result.Updated!=1 { t.Fatal(result) }
	page,err:=s.List(ctx,ListRequest{})
	must(t,err)
	if len(page.Items)!=1 || page.Items[0].Name!="Remote change" { t.Fatal(page) }
	current,err:=s.Contact(ctx,page.Items[0].ID)
	must(t,err)
	current.Name="Local change"
	must(t,s.Save(ctx,*current))
	record.ETag="\"3\""
	record.Contact.Name="Another remote change"
	result,err=s.applyCardDAV(ctx,account,[]cardDAVRecord{record})
	must(t,err)
	if result.Conflicts!=1 || result.Updated!=0 { t.Fatal(result) }
	result,err=s.applyCardDAV(ctx,account,nil)
	must(t,err)
	if result.Missing!=1 { t.Fatal(result) }
	current,err=s.Contact(ctx,current.ID)
	must(t,err)
	if current.Name!="Local change" { t.Fatal(current) }
}

func TestCardDAVReport(t *testing.T) {
	var foreign atomic.Bool
	server:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		user,pass,ok:=r.BasicAuth()
		if !ok || user!="me" || pass!="secret" || r.Method!="REPORT" || r.URL.Path!="/book/" {
			t.Error("unexpected request")
			w.WriteHeader(401)
			return
		}
		w.WriteHeader(207)
		href := "/book/contact.vcf"
		if foreign.Load() { href = "https://foreign.test/book/contact.vcf" }
		fmt.Fprintf(w, `<D:multistatus xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav"><D:response><D:href>%s</D:href><D:propstat><D:prop><D:getetag>"1"</D:getetag><C:address-data>BEGIN:VCARD
VERSION:4.0
FN:Example
UID:remote-uid
END:VCARD
</C:address-data></D:prop><D:status>HTTP/1.1 200 OK</D:status></D:propstat></D:response></D:multistatus>`, href)
	}))
	defer server.Close()
	a:=cardDAVAccount{Endpoint:server.URL+"/book/",Username:"me"}
	records,err:=fetchCardDAV(t.Context(),server.Client(),a,"secret")
	must(t,err)
	if len(records)!=1 || records[0].UID!="remote-uid" || records[0].Contact.Name!="Example" { t.Fatal(records) }
	foreign.Store(true)
	if _,err:=fetchCardDAV(t.Context(),server.Client(),a,"secret");err==nil { t.Fatal("foreign href accepted") }
	for _,raw:=range []string{"http://example.test/book/","https://user:pass@example.test/book/","https://example.test/","https://example.test/book/?x=1","https://example.test/book/../other/"} {
		if _,err:=cardDAVURL(raw);err==nil { t.Fatal("accepted",raw) }
	}
	if u,err:=cardDAVURL("https://example.test/book");err!=nil || !strings.HasSuffix(u.String(),"/book/") { t.Fatal(u,err) }
}

package plugins

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/pavlith/milo/plugins/contact"
	contactBackend "github.com/pavlith/milo/plugins/contact/backend"
	"github.com/pavlith/milo/plugins/mail"
	mailBackend "github.com/pavlith/milo/plugins/mail/backend"
	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestContactMailCapabilities(t *testing.T) {
	platform := BundleInfo{Platforms: []string{"android-arm64"}}
	var draftEmail, draftID string
	mailBundle := Bundle{BundleInfo: platform, Manifest: mail.BundledManifest(), Locales: mail.Locales, Backend: func() milo.Handler {
		handler := mailBackend.Handler()
		handler.Actions[mailOwner+".compose-contact"] = func(_ context.Context, args map[string]string) error {
			draftEmail, draftID = args["email"], args["id"]
			return nil
		}
		return handler
	}}
	contacts := Bundle{BundleInfo: platform, Manifest: contact.BundledManifest(), Locales: contact.Locales, Backend: contactBackend.Handler}
	other := testBundle()
	host, _ := testHost(t, func(dir string, services Services) *Host {
		host, err := newBundled(dir, services, nil, "android-arm64", []Bundle{mailBundle, contacts, other})
		if err != nil {
			t.Fatal(err)
		}
		return host
	})
	w := NewWorkbench(host)
	start := func(owner string) string {
		t.Helper()
		activation, err := w.Prepare(t.Context(), owner)
		if err != nil {
			t.Fatal(err)
		}
		if err := w.Commit(t.Context(), owner, activation.Session); err != nil {
			t.Fatal(err)
		}
		return activation.Session
	}
	check := func(reply Reply, code int) {
		t.Helper()
		if code == 0 && reply.Error == nil {
			return
		}
		if code == 0 || reply.Error == nil || reply.Error.Code != code {
			t.Fatalf("want %d: %+v", code, reply)
		}
	}
	mailSession := start(mailOwner)
	callMail := func(input string) Reply {
		return w.Call(t.Context(), mailOwner, mailSession, contactMailCall, input)
	}
	if reply := callMail(`{"operation":"available"}`); reply.JSON != "false" || reply.Error != nil {
		t.Fatalf("inactive peer: %+v", reply)
	}
	contactsSession := start(contactOwner)
	otherSession := start(fixture)
	check(w.Call(t.Context(), fixture, otherSession, contactMailCall, `{"operation":"search","search":"Eva"}`), protocol.PermissionDenied)
	check(callMail(`{"operation":"compose","email":"eva@example.test"}`), protocol.PermissionDenied)
	check(callMail(`{"operation":"add","email":"Eva <eva@example.test>"}`), protocol.InvalidArguments)
	check(w.Call(t.Context(), mailOwner, mailSession, "data.query", `{"id":"pavlith.contact.list","input":{}}`), protocol.PermissionDenied)
	check(w.Call(t.Context(), mailOwner, mailSession, "action.invoke", `{"id":"pavlith.contact.open","args":{"resource":"example"}}`), protocol.PermissionDenied)
	if _, denied := host.call(t.Context(), host.find(mailOwner, mailSession), false, contactMailCall, json.RawMessage(`{"operation":"available"}`)); denied == nil {
		t.Fatal("backend could use the UI integration")
	}
	reply := callMail(`{"operation":"add","name":"Ева","email":"eva@example.test"}`)
	check(reply, 0)
	var contactRoute contactMailRoute
	if err := json.Unmarshal([]byte(reply.JSON), &contactRoute); err != nil ||
		contactRoute.Target != contactOwner || contactRoute.Session != contactsSession ||
		contactRoute.Action.ID != contactOwner+".open" || !contactResource.MatchString(contactRoute.Action.Args["resource"]) {
		t.Fatalf("contact route: %+v %v", contactRoute, err)
	}
	if reply := callMail(`{"operation":"open","email":"eva@example.test"}`); reply.Error != nil {
		t.Fatalf("open sender: %+v", reply)
	}
	for _, req := range []string{`{"operation":"search","search":"ЕВА"}`, `{"operation":"find","email":"eva@example.test"}`} {
		reply = callMail(req)
		check(reply, 0)
		var matches []recipient
		if err := protocol.Decode([]byte(reply.JSON), &matches); err != nil || len(matches) != 1 ||
			matches[0].ID != contactRoute.Action.Args["resource"] || matches[0].Name != "Ева" {
			t.Fatalf("recipient projection: %s %v", reply.JSON, err)
		}
	}
	reply = w.Call(t.Context(), contactOwner, contactsSession, contactMailCall, `{"operation":"compose","email":"eva@example.test"}`)
	check(reply, 0)
	var mailRoute contactMailRoute
	if err := json.Unmarshal([]byte(reply.JSON), &mailRoute); err != nil ||
		mailRoute.Target != mailOwner || mailRoute.Session != mailSession || mailRoute.Action.ID != mailOwner+".open-draft" ||
		draftID == "" || mailRoute.Action.Args["resource"] != draftID || draftEmail != "eva@example.test" {
		t.Fatalf("compose route: %+v %v", mailRoute, err)
	}
	w.Deactivate(contactOwner, contactsSession)
	check(callMail(`{"operation":"search","search":"Eva"}`), protocol.Unavailable)
	check(w.Call(t.Context(), contactOwner, contactsSession, contactMailCall, `{"operation":"available"}`), protocol.Unavailable)
}

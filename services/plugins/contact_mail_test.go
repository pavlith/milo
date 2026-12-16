package plugins

import (
	"context"
	"encoding/json"
	"os"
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
	mailBundle := Bundle{BundleInfo: platform, Manifest: mail.BundledManifest(), Locales: mail.Locales, Backend: func() milo.Handler {
		handler := mailBackend.Handler()
		handler.Integrations["pavlith.mail.compose-recipient"] = func(_ context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
			if string(input) != `{"email":"eva@example.test"}` {
				return protocol.IntegrationResult{}, invalid()
			}
			return protocol.IntegrationResult{
				Action: &protocol.Reference{ID: "pavlith.mail.open-draft", Args: map[string]string{"resource": "test-draft"}},
			}, nil
		}
		return handler
	}}
	contacts := Bundle{BundleInfo: platform, Manifest: contact.BundledManifest(), Locales: contact.Locales, Backend: contactBackend.Handler}
	other := testBundle()
	other.Manifest.Permissions = append(other.Manifest.Permissions, integrationCall)
	other.Manifest.Capabilities = &protocol.Capabilities{Requires: []protocol.CapabilityUse{{
		Capability: protocol.Capability{ID: protocol.ResourceReferencesCapabilityID, Version: 1},
		Operations: []string{"search", "open"},
	}}}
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
	const mailOwner, contactOwner = "pavlith.mail", "pavlith.contact"
	mailSession := start(mailOwner)
	callMail := func(op, input string) Reply {
		return w.Call(t.Context(), mailOwner, mailSession, integrationCall,
			`{"id":"contacts.recipients","version":1,"operation":"`+op+`","input":`+input+`}`)
	}
	available := `{"id":"contacts.recipients","version":1,"operation":"search"}`
	if reply := w.Call(t.Context(), mailOwner, mailSession, integrationAvailable, available); reply.JSON != "false" || reply.Error != nil {
		t.Fatalf("inactive peer: %+v", reply)
	}
	contactsSession := start(contactOwner)
	otherSession := start(fixture)
	check(w.Call(t.Context(), fixture, otherSession, integrationCall,
		`{"id":"contacts.recipients","version":1,"operation":"search","input":{"search":"Eva"}}`), protocol.PermissionDenied)
	check(callMail("compose", `{"email":"eva@example.test"}`), protocol.PermissionDenied)
	check(callMail("add", `{"email":"Eva <eva@example.test>"}`), protocol.InvalidArguments)
	check(w.Call(t.Context(), mailOwner, mailSession, "data.query", `{"id":"pavlith.contact.list","input":{}}`), protocol.PermissionDenied)
	check(w.Call(t.Context(), mailOwner, mailSession, "action.invoke", `{"id":"pavlith.contact.open","args":{"resource":"example"}}`), protocol.PermissionDenied)
	check(w.Call(t.Context(), contactOwner, contactsSession, "data.query", `{"id":"pavlith.contact.recipient-add","input":{"email":"eva@example.test"}}`), protocol.Unavailable)
	check(w.Call(t.Context(), contactOwner, contactsSession, "action.invoke", `{"id":"pavlith.contact.recipient-add","args":{}}`), protocol.PermissionDenied)
	reply := callMail("add", `{"name":"Ева","email":"eva@example.test"}`)
	check(reply, 0)
	var contactReply integrationReply
	if err := json.Unmarshal([]byte(reply.JSON), &contactReply); err != nil || contactReply.Route == nil ||
		contactReply.Route.Target != contactOwner || contactReply.Route.Session != contactsSession ||
		contactReply.Route.Action.ID != contactOwner+".open" || contactReply.Route.Action.Args["resource"] == "" {
		t.Fatalf("contact route: %+v %v", contactReply.Route, err)
	}
	const searchDirectory = `{"id":"milo.resource.references","version":1,"provider":"pavlith.contact","resourceType":"contact","operation":"search","input":{"search":"Ева"}}`
	check(w.Call(t.Context(), mailOwner, mailSession, integrationCall, searchDirectory), protocol.PermissionDenied)
	directory := w.Call(t.Context(), fixture, otherSession, integrationCall, searchDirectory)
	check(directory, 0)
	id := contactReply.Route.Action.Args["resource"]
	if directory.JSON != `{"value":[{"id":"`+id+`","name":"Ева"}]}` {
		t.Fatalf("directory projection: %s", directory.JSON)
	}
	for _, term := range []string{id, "milo://pavlith.contact/contact/" + id} {
		input, err := json.Marshal(map[string]string{"search": term})
		if err != nil {
			t.Fatal(err)
		}
		match := w.Call(t.Context(), fixture, otherSession, integrationCall,
			`{"id":"milo.resource.references","version":1,"provider":"pavlith.contact","resourceType":"contact","operation":"search","input":`+string(input)+`}`)
		check(match, 0)
		if match.JSON != directory.JSON {
			t.Fatalf("exact reference lookup: %s", match.JSON)
		}
	}
	openDirectory := w.Call(t.Context(), fixture, otherSession, integrationCall,
		`{"id":"milo.resource.references","version":1,"provider":"pavlith.contact","resourceType":"contact","operation":"open","input":{"id":"`+id+`"}}`)
	check(openDirectory, 0)
	var opened integrationReply
	if err := protocol.Decode([]byte(openDirectory.JSON), &opened); err != nil || opened.Route == nil ||
		opened.Route.Target != contactOwner || opened.Route.Action.ID != contactOwner+".open" ||
		opened.Route.Action.Args["resource"] != id {
		t.Fatalf("directory route: %+v %v", opened.Route, err)
	}
	if reply := callMail("open", `{"email":"eva@example.test"}`); reply.Error != nil {
		t.Fatalf("open sender: %+v", reply)
	}
	for op, input := range map[string]string{"search": `{"search":"ЕВА"}`, "find": `{"email":"eva@example.test"}`} {
		reply = callMail(op, input)
		check(reply, 0)
		var matches []contactBackend.Recipient
		var resolved integrationReply
		if err := protocol.Decode([]byte(reply.JSON), &resolved); err != nil {
			t.Fatal(err)
		}
		if err := protocol.Decode(resolved.Value, &matches); err != nil || len(matches) != 1 ||
			matches[0].ID != contactReply.Route.Action.Args["resource"] || matches[0].Name != "Ева" {
			t.Fatalf("recipient projection: %s %v", reply.JSON, err)
		}
	}
	reply = w.Call(t.Context(), contactOwner, contactsSession, integrationCall,
		`{"id":"mail.compose","version":1,"operation":"draft","input":{"email":"eva@example.test"}}`)
	check(reply, 0)
	var mailReply integrationReply
	if err := json.Unmarshal([]byte(reply.JSON), &mailReply); err != nil || mailReply.Route == nil ||
		mailReply.Route.Target != mailOwner || mailReply.Route.Session != mailSession ||
		mailReply.Route.Action.ID != mailOwner+".open-draft" || mailReply.Route.Action.Args["resource"] != "test-draft" {
		t.Fatalf("compose route: %+v %v", mailReply.Route, err)
	}
	w.Deactivate(contactOwner, contactsSession)
	check(callMail("search", `{"search":"Eva"}`), protocol.Unavailable)
}

// The standalone Linux manifest must remain installable after changing open
// from an editor action to a resource dialog. Bundled mobile keeps the editor.
func TestContactDesktopDialogManifest(t *testing.T) {
	data, err := os.ReadFile("../../plugins/contact/manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var desktop protocol.Manifest
	if err := protocol.Decode(data, &desktop); err != nil {
		t.Fatal(err)
	}
	for name, manifest := range map[string]protocol.Manifest{
		"desktop": desktop,
		"bundled": contact.BundledManifest(),
	} {
		t.Run(name, func(t *testing.T) {
			if err := readBundledDictionaries(&manifest, contact.Locales); err != nil {
				t.Fatal(err)
			}
			var err error
			if name == "desktop" {
				err = validateManifest(manifest, "linux-amd64")
			} else {
				err = validateContributions(manifest, true, true)
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, action := range manifest.Contributes.Actions {
				if action.ID != manifest.ID+".open" {
					continue
				}
				if !action.AcceptsArguments ||
					(name == "desktop" && (action.Dialog != manifest.ID+".view-dialog" || action.Editor != "")) ||
					(name == "bundled" && (action.Editor != manifest.ID+".editor" || action.Dialog != "")) {
					t.Fatalf("wrong open route: %+v", action)
				}
				return
			}
			t.Fatal("missing open action")
		})
	}
}

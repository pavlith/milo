package plugins

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"net/mail"
	"regexp"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	contactOwner    = "pavlith.contact"
	mailOwner       = "pavlith.mail"
	contactsGrant   = "integration.contacts"
	mailGrant       = "integration.mail"
	contactMailCall = "contact-mail"
)

var contactResource = regexp.MustCompile(`^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$`)

type contactMailRequest struct {
	Operation string `json:"operation"`
	Search    string `json:"search,omitempty"`
	Name      string `json:"name,omitempty"`
	Email     string `json:"email,omitempty"`
}

type recipient struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type contactMailRoute struct {
	Target  string             `json:"target"`
	Session string             `json:"session"`
	Action  protocol.Reference `json:"action"`
}

func emailOK(email string) bool {
	address, err := mail.ParseAddress(email)
	return len(email) <= 160 && err == nil && address.Address == email && address.Name == ""
}

func (h *Host) contactMail(ctx context.Context, source *session, ui bool, params json.RawMessage) (any, *protocol.Error) {
	caller := source.Manifest.ID
	var targetID, grant, reciprocal string
	switch caller {
	case mailOwner:
		targetID, grant, reciprocal = contactOwner, contactsGrant, mailGrant
	case contactOwner:
		targetID, grant, reciprocal = mailOwner, mailGrant, contactsGrant
	default:
		return nil, denied()
	}
	var req contactMailRequest
	if len(params) > 1024 || protocol.Decode(params, &req) != nil {
		return nil, invalid()
	}
	if !ui || !source.grant(grant) {
		if ui && req == (contactMailRequest{Operation: "available"}) {
			return false, nil
		}
		return nil, denied()
	}
	switch req.Operation {
	case "available":
		if req != (contactMailRequest{Operation: "available"}) {
			return nil, invalid()
		}
	case "search":
		if caller != mailOwner {
			return nil, denied()
		}
		if len(req.Search) > 192 || req.Name != "" || req.Email != "" {
			return nil, invalid()
		}
	case "find", "open", "add":
		if caller != mailOwner {
			return nil, denied()
		}
		if req.Search != "" || !emailOK(req.Email) || len(req.Name) > 192 ||
			(req.Name != "" && req.Operation != "add") {
			return nil, invalid()
		}
	case "compose":
		if caller != contactOwner {
			return nil, denied()
		}
		if req.Search != "" || req.Name != "" || !emailOK(req.Email) {
			return nil, invalid()
		}
	default:
		return nil, invalid()
	}

	h.mu.Lock()
	target := h.sessions[targetID]
	h.mu.Unlock()
	available := target != nil && target.ready.Load() && target.ctx.Err() == nil && target.grant(reciprocal) &&
		target.backend != nil && target.backend.available()
	if req.Operation == "available" {
		return available, nil
	}
	if !available {
		return nil, unavailable()
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stopSource := context.AfterFunc(source.ctx, cancel)
	defer stopSource()
	stopTarget := context.AfterFunc(target.ctx, cancel)
	defer stopTarget()

	route := func(id, resource string) (any, *protocol.Error) {
		ref := protocol.Reference{ID: id, Args: map[string]string{"resource": resource}}
		if ctx.Err() != nil || !target.ready.Load() || !target.reference(ref) {
			return nil, unavailable()
		}
		return contactMailRoute{Target: targetID, Session: target.Session, Action: ref}, nil
	}
	if req.Operation == "compose" {
		id := rand.Text()
		if err := target.backend.invoke(ctx, protocol.Reference{ID: mailOwner + ".compose-contact",
			Args: map[string]string{"id": id, "email": req.Email}}); err != nil {
			return nil, unavailable()
		}
		return route(mailOwner+".open-draft", id)
	}
	if req.Operation == "add" {
		if err := target.backend.invoke(ctx, protocol.Reference{ID: contactOwner + ".add-sender",
			Args: map[string]string{"email": req.Email, "name": req.Name}}); err != nil {
			return nil, unavailable()
		}
	}
	term := req.Search
	if req.Email != "" {
		term = req.Email
	}
	input, _ := json.Marshal(struct {
		Search string `json:"search"`
		Exact  bool   `json:"exact"`
	}{term, req.Email != ""})
	raw, err := target.backend.queryData(ctx, protocol.DataRequest{ID: contactOwner + ".mail-recipients", Input: input})
	if err != nil || ctx.Err() != nil || len(raw) > protocol.MaxDataReply {
		return nil, unavailable()
	}
	var sourceItems []recipient
	if protocol.Decode(raw, &sourceItems) != nil || len(sourceItems) > 16 {
		return nil, unavailable()
	}
	items := make([]recipient, 0, len(sourceItems))
	for _, item := range sourceItems {
		if contactResource.MatchString(item.ID) && len(item.Name) <= 192 && emailOK(item.Email) &&
			(req.Email == "" || strings.EqualFold(req.Email, item.Email)) {
			items = append(items, item)
		}
	}
	switch req.Operation {
	case "open", "add":
		if len(items) == 0 {
			return nil, unavailable()
		}
		return route(contactOwner+".open", items[0].ID)
	default:
		return items, nil
	}
}

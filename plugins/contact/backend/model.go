package backend

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const ID = "pavlith.contact"

const (
	Person       = "person"
	Organization = "organization"
	pageSize     = 24
	maxChannels  = 16
	maxGroups    = 64
	maxAvatar    = 4500
)

type Contact struct {
	ID           string           `json:"id"`
	Kind         string           `json:"kind"`
	Name         string           `json:"name"`
	Organization string           `json:"organization"`
	JobTitle     string           `json:"jobTitle"`
	Address      string           `json:"address"`
	Birthday     string           `json:"birthday"`
	Notes        string           `json:"notes"`
	Favorite     bool             `json:"favorite"`
	Revision     int              `json:"revision"`
	Channels     []ContactChannel `json:"channels"`
	Groups       []string         `json:"groups"`
	Avatar       string           `json:"avatar,omitempty"`
}

type ContactChannel struct {
	Kind  string `json:"kind"`
	Value string `json:"value"`
}

type ContactGroup struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Revision int    `json:"revision"`
}

type ContactGroupMembership struct {
	ContactID string
	GroupID   string
}

type Summary struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	Name         string `json:"name"`
	Organization string `json:"organization"`
	Email        string `json:"email"`
	Phone        string `json:"phone"`
	JobTitle     string `json:"jobTitle"`
	Favorite     bool   `json:"favorite"`
	Revision     int    `json:"revision"`
}

type ListRequest struct {
	Search   string `json:"search"`
	Kind     string `json:"kind"`
	Favorite bool   `json:"favorite"`
	Group    string `json:"group"`
	Sort     string `json:"sort"`
	After    string `json:"after"`
}

type Page struct {
	Items []Summary `json:"items"`
	Next  string    `json:"next"`
}

var channelKinds = []string{"email", "phone", "website", "social"}

func invalid() error {
	return &protocol.Error{Code: protocol.InvalidArguments, Message: "invalid contact request"}
}

func unavailable() error {
	return &protocol.Error{Code: protocol.Unavailable, Message: "contact unavailable or changed"}
}

func validID(id string) bool {
	if len(id) != 36 {
		return false
	}
	for i, value := range []byte(id) {
		switch i {
		case 8, 13, 18, 23:
			if value != '-' {
				return false
			}
		default:
			if (value < '0' || value > '9') && (value < 'a' || value > 'f') {
				return false
			}
		}
	}
	return true
}

func textOK(text string, limit int) bool {
	return len(text) <= limit && utf8.ValidString(text) && strings.IndexFunc(text, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\t'
	}) < 0
}

func normalizedChannel(channel ContactChannel) string {
	if channel.Kind == "phone" {
		return strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, channel.Value)
	}
	return strings.ToLower(strings.TrimSpace(channel.Value))
}

func cleanContact(contact *Contact) error {
	contact.Name = strings.TrimSpace(contact.Name)
	if !validID(contact.ID) || contact.Revision < 0 || !slices.Contains([]string{Person, Organization}, contact.Kind) ||
		contact.Name == "" || !textOK(contact.Name, 192) || !textOK(contact.JobTitle, 192) ||
		!textOK(contact.Address, 480) || !textOK(contact.Notes, 1200) || len(contact.Channels) > maxChannels ||
		len(contact.Groups) > maxGroups || contact.Avatar != "" ||
		(contact.Organization != "" && (!validID(contact.Organization) || contact.Kind != Person)) {
		return invalid()
	}
	if contact.Birthday != "" {
		if _, err := time.Parse(time.DateOnly, contact.Birthday); err != nil {
			return invalid()
		}
	}
	seen := map[string]bool{}
	for i, channel := range contact.Channels {
		channel.Value = strings.TrimSpace(channel.Value)
		key := channel.Kind + ":" + normalizedChannel(channel)
		if !slices.Contains(channelKinds, channel.Kind) || !textOK(channel.Value, 192) ||
			normalizedChannel(channel) == "" || seen[key] {
			return invalid()
		}
		contact.Channels[i] = channel
		seen[key] = true
	}
	for _, group := range contact.Groups {
		if !validID(group) {
			return invalid()
		}
	}
	return nil
}

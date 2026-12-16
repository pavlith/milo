package backend

import (
	"context"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// contactSearch is the contact-only provider used by the bundled frontend.
func contactSearch(s *Store, ctx context.Context, req protocol.Query) ([]protocol.Result, error) {
	if req.Limit < 1 {
		return nil, invalid()
	}
	page, err := s.List(ctx, ListRequest{Search: req.Query})
	if err != nil {
		return nil, err
	}
	results := make([]protocol.Result, 0, min(len(page.Items), req.Limit))
	for _, item := range page.Items[:min(len(page.Items), req.Limit)] {
		results = append(results, result(item.ID, item.Name, item.Email, "open", item.ID))
	}
	return results, nil
}

func result(id, name, description, action, resource string) protocol.Result {
	ref := ""
	if action == "open" {
		ref = (protocol.ResourceRef{Owner: ID, Type: "contact", ID: resource}).URI()
	}
	return protocol.Result{ID: id, Title: name, Description: description, Resource: ref,
		Action: &protocol.Reference{ID: ID + "." + action, Args: map[string]string{"resource": resource}}}
}

func directorySearch(s *Store, ctx context.Context, req protocol.Query) ([]protocol.Result, error) {
	if req.Limit < 1 || !textOK(req.Query, 192) {
		return nil, invalid()
	}
	terms := strings.Fields(strings.ToLower(req.Query))
	if len(terms) == 0 {
		return nil, nil
	}
	var categories [3][]protocol.Result
	for index, kind := range []string{Person, Organization} {
		page, err := s.List(ctx, ListRequest{Search: req.Query, Kind: kind})
		if err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			match := result(item.ID, item.Name, "", "open", item.ID)
			key, icon := "contact", "contact"
			if kind == Organization {
				key, icon = "organization", "building"
			}
			match.Icon = icon
			match.DescriptionMessage = &protocol.MessageRef{Key: key}
			if item.Email != "" {
				match.DescriptionMessage = &protocol.MessageRef{Key: "search_" + key, Args: []string{item.Email}}
			}
			categories[index] = append(categories[index], match)
		}
	}
	groups, err := s.Groups(ctx)
	if err != nil {
		return nil, err
	}
	for _, group := range groups {
		name := strings.ToLower(group.Name)
		matches := true
		for _, term := range terms {
			if !strings.Contains(name, term) {
				matches = false
				break
			}
		}
		if matches {
			match := result("group."+group.ID, group.Name, "", "browse", "group:"+group.ID)
			match.Icon = "folder"
			match.DescriptionMessage = &protocol.MessageRef{Key: "search_group"}
			categories[2] = append(categories[2], match)
		}
	}

	// Alternate types so a large number of people cannot hide matching groups
	// or organizations before the Workbench's bounded result list is filled.
	var results []protocol.Result
	for i := 0; i < max(len(categories[0]), len(categories[1]), len(categories[2])); i++ {
		for _, category := range categories {
			if i < len(category) {
				results = append(results, category[i])
				if len(results) == req.Limit {
					return results, nil
				}
			}
		}
	}
	return results, nil
}

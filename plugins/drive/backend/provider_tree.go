package backend

import (
	"context"
	"strings"
)

// Limits bound metadata memory and work before creating any destination.
const copyTreeLimit = 1000
const copyTreeDepth = 32

type copyNode struct {
	entry Entry
	children []*copyNode
}

func validTreeEntry(item Entry) error {
	if item.Trashed || !nameOK(item.Name) || strings.TrimSpace(item.Name) != item.Name ||
		(item.Kind != "file" && item.Kind != "folder") {
		return errUnsupported
	}
	if item.Kind == "file" && (item.Size < 0 || item.Size > MaxFileBytes) {
		return failure("tooLarge")
	}
	return nil
}

func sameCopyEntry(a, b Entry) bool {
	return a.ID == b.ID && a.Kind == b.Kind && a.Name == b.Name && a.Parent == b.Parent &&
		a.Path == b.Path && a.Revision == b.Revision && a.Version == b.Version &&
		a.Updated == b.Updated && a.Size == b.Size && a.Trashed == b.Trashed
}

func planProviderTree(ctx context.Context, source fileProvider, root Entry) (*copyNode, int64, error) {
	seen := map[string]bool{}
	var total int64
	var walk func(Entry, int) (*copyNode, error)
	walk = func(item Entry, depth int) (*copyNode, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if depth > copyTreeDepth || len(seen) >= copyTreeLimit {
			return nil, failure("copyTreeLimit")
		}
		if item.ID == "" || seen[item.ID] {
			return nil, failure("fileChanged")
		}
		if err := validTreeEntry(item); err != nil {
			return nil, err
		}
		seen[item.ID] = true
		node := &copyNode{entry: item}
		if item.Kind == "file" {
			total += int64(item.Size)
			return node, nil
		}
		cursors := map[string]bool{}
		names := map[string]bool{}
		for after := ""; ; {
			if cursors[after] {
				return nil, failure("fileChanged")
			}
			cursors[after] = true
			if len(cursors) > copyTreeLimit {
				return nil, failure("copyTreeLimit")
			}
			page, err := source.list(ctx, browseRequest{Resource: item.ID, After: after, Sort: "name", Mixed: true})
			if err != nil {
				return nil, err
			}
			for _, child := range page.Items {
				actual, err := source.entry(ctx, child.ID)
				if err != nil {
					return nil, err
				}
				if actual.Parent != item.ID || actual.Name != child.Name || actual.Revision != child.Revision ||
					actual.Updated != child.Updated || actual.Size != child.Size {
					return nil, failure("fileChanged")
				}
				// Local uses case-insensitive names. Reject ambiguous trees
				// before starting the copy rather than silently merging them.
				key := strings.ToLower(actual.Name)
				if names[key] {
					return nil, errConflict
				}
				names[key] = true
				nested, err := walk(actual, depth+1)
				if err != nil {
					return nil, err
				}
				node.children = append(node.children, nested)
			}
			if page.Next == "" {
				break
			}
			after = page.Next
		}
		return node, nil
	}
	plan, err := walk(root, 0)
	return plan, total, err
}

func copyProviderTree(ctx context.Context, source, destination fileProvider, plan *copyNode, parent string, report func(int64)) error {
	folder, err := destination.entry(ctx, parent)
	if err != nil {
		return err
	}
	if folder.Kind != "folder" || folder.Trashed {
		return errUnsupported
	}
	var done int64
	created := false
	var write func(*copyNode, string) error
	write = func(node *copyNode, target string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		item := node.entry
		current, err := source.entry(ctx, item.ID)
		if err != nil {
			return err
		}
		if !sameCopyEntry(current, item) {
			return failure("fileChanged")
		}
		if item.Kind == "file" {
			err := copyProviderFile(ctx, source, destination, item, Ref{ID: item.ID, Revision: item.Revision}, target,
				func(n int64) { report(done+n) })
			if err == nil {
				done += int64(item.Size)
			}
			return err
		}
		folder, err := destination.apply(ctx, fileOperation{Operation: "mkdir", Parent: target, Name: item.Name}, Ref{})
		if err != nil {
			return err
		}
		created = true
		if folder == nil || folder.ID == "" || folder.Kind != "folder" || folder.Trashed ||
			folder.Parent != target || folder.Name != item.Name {
			return failure("fileChanged")
		}
		for _, child := range node.children {
			if err := write(child, folder.ID); err != nil {
				return err
			}
		}
		return nil
	}
	if err := write(plan, parent); err != nil {
		if created {
			// A partial tree may contain user changes. Never remove it
			// automatically or merge into it on retry.
			return failure("copyPartial")
		}
		return err
	}
	return nil
}

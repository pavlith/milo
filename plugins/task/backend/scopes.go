package backend

import (
	"slices"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

// Keep saved scopes relative to the local calendar rather than storing a
// date that would make Today and Overdue stale after reopening a view.
const scopeSchema = `
ALTER TABLE saved_views ADD COLUMN scope TEXT NOT NULL DEFAULT ''
 CHECK(scope IN ('','today','upcoming','overdue','completed'));
`

func validScope(scope string) bool {
	return slices.Contains([]string{"", "today", "upcoming", "overdue", "completed"}, scope)
}

func scopeConditions(scope, today string) ([]string, []any, error) {
	if !validScope(scope) {
		return nil, nil, local.Invalid()
	}
	if scope == "" {
		return nil, nil, nil
	}
	if scope == "completed" {
		return []string{"status IN (SELECT id FROM task_statuses WHERE category='completed')"}, nil, nil
	}
	if today == "" {
		today = time.Now().Format(time.DateOnly)
	}
	if _, err := time.Parse(time.DateOnly, today); err != nil {
		return nil, nil, local.Invalid()
	}
	active := "status IN (SELECT id FROM task_statuses WHERE category NOT IN ('completed','cancelled'))"
	switch scope {
	case "today":
		return []string{active, "due=?"}, []any{today}, nil
	case "upcoming":
		return []string{active, "due>?"}, []any{today}, nil
	case "overdue":
		return []string{active, "due<>''", "due<?"}, []any{today}, nil
	}
	return nil, nil, local.Invalid()
}

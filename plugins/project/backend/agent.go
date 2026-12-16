package backend

import (
	"context"
	"crypto/rand"
	"encoding/hex"

	"github.com/pavlith/milo/sdk/go/local"
)

// AgentCreate exposes one narrowly scoped, insert-only operation. The host
// confirms the exact arguments before invoking it; the plugin validates them again.
func (s *Store) AgentCreate(ctx context.Context, args map[string]string) error {
	for key, value := range args {
		switch key {
		case "title", "notes", "due", "priority":
			if len(value) > 512 {
				return local.Invalid()
			}
		default:
			return local.Invalid()
		}
	}
	priority := args["priority"]
	if priority == "" {
		priority = "normal"
	}
	var status string
	if err := s.QueryRowContext(ctx, "SELECT id FROM task_statuses WHERE is_default=1").Scan(&status); err != nil {
		return err
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return err
	}
	return s.Save(ctx, Task{
		Ref: Ref{ID: hex.EncodeToString(id[:])}, Title: args["title"], Notes: args["notes"],
		Due: args["due"], Priority: priority, Status: status,
	})
}

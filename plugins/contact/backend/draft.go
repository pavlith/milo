package backend

import (
	"context"
	"database/sql"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

type avatarStageRequest struct {
	EntryRef
	Token string `json:"token"`
	Image string `json:"image"`
}

type stagedAvatar struct {
	ref     EntryRef
	image   []byte
	expires time.Time
}

type saveDraftRequest struct {
	Contact
	AvatarToken string `json:"avatarToken,omitempty"`
}

// The avatar can exceed the remaining action payload budget for a full
// contact. Stage it in activation-local memory and consume it in the save
// transaction. Staging never writes to the address book.
func (s *Store) stageAvatar(ctx context.Context, request avatarStageRequest) error {
	if !validID(request.ID) || !validID(request.Token) || request.Revision < 0 {
		return invalid()
	}
	image, err := decodeAvatar(request.Image)
	if err != nil {
		return err
	}
	s.avatarMu.Lock()
	defer s.avatarMu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	now := time.Now()
	for key, staged := range s.avatars {
		if !staged.expires.After(now) || staged.ref == request.EntryRef {
			delete(s.avatars, key)
		}
	}
	if len(s.avatars) >= 16 {
		return unavailable()
	}
	s.avatars[request.Token] = stagedAvatar{request.EntryRef, image, now.Add(time.Minute)}
	return nil
}

func (s *Store) saveDraft(ctx context.Context, request saveDraftRequest) error {
	if request.AvatarToken == "" {
		return s.Save(ctx, request.Contact)
	}
	s.avatarMu.Lock()
	staged, present := s.avatars[request.AvatarToken]
	ref := EntryRef{request.ID, request.Revision}
	if present && staged.ref == ref {
		delete(s.avatars, request.AvatarToken)
	}
	s.avatarMu.Unlock()
	if !present || staged.ref != ref || !staged.expires.After(time.Now()) {
		return unavailable()
	}
	return local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		if err := saveContact(ctx, tx, request.Contact); err != nil {
			return err
		}
		return changed(tx.ExecContext(ctx, "UPDATE contacts SET avatar=? WHERE id=?", staged.image, request.ID))
	})
}

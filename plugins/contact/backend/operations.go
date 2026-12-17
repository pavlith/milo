package backend

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"image/jpeg"
	"net/mail"
	"slices"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
)

func newID() string {
	id := make([]byte, 16)
	_, _ = rand.Read(id)
	id[6] = (id[6] & 15) | 64
	id[8] = (id[8] & 63) | 128
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
}

func (s *Store) Groups(ctx context.Context) ([]ContactGroup, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id,name,revision FROM contact_groups ORDER BY name_key,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	groups := []ContactGroup{}
	for rows.Next() {
		var group ContactGroup
		if err := rows.Scan(&group.ID, &group.Name, &group.Revision); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

func (s *Store) SaveGroup(ctx context.Context, group ContactGroup) error {
	group.Name = strings.TrimSpace(group.Name)
	if !validID(group.ID) || group.Name == "" || !textOK(group.Name, 120) || group.Revision < 0 {
		return invalid()
	}
	key := strings.ToLower(group.Name)
	if group.Revision == 0 {
		return local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
			var count int
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM contact_groups").Scan(&count); err != nil {
				return err
			}
			if count >= maxGroups {
				return invalid()
			}
			return changed(tx.ExecContext(ctx, "INSERT INTO contact_groups VALUES(?,?,?,1) ON CONFLICT DO NOTHING", group.ID, group.Name, key))
		})
	}
	return changed(s.db.ExecContext(ctx, "UPDATE OR IGNORE contact_groups SET name=?,name_key=?,revision=revision+1 WHERE id=? AND revision=?",
		group.Name, key, group.ID, group.Revision))
}

func (s *Store) DeleteGroup(ctx context.Context, id string, revision int) error {
	if !validID(id) || revision < 1 {
		return invalid()
	}
	return local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "UPDATE contacts SET revision=revision+1 WHERE id IN (SELECT contact FROM contact_memberships WHERE group_id=?)", id); err != nil {
			return err
		}
		return changed(tx.ExecContext(ctx, "DELETE FROM contact_groups WHERE id=? AND revision=?", id, revision))
	})
}

type EntryRef struct {
	ID       string `json:"id"`
	Revision int    `json:"revision"`
}

type Batch struct {
	Entries   []EntryRef `json:"entries"`
	Operation string     `json:"operation"`
	Group     string     `json:"group,omitempty"`
}

func (s *Store) Batch(ctx context.Context, batch Batch) error {
	if len(batch.Entries) < 1 || len(batch.Entries) > pageSize ||
		!slices.Contains([]string{"delete", "favorite", "unfavorite", "group", "ungroup"}, batch.Operation) ||
		((batch.Operation == "group" || batch.Operation == "ungroup") && !validID(batch.Group)) {
		return invalid()
	}
	return local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		verified := make(map[string]bool, len(batch.Entries))
		for _, item := range batch.Entries {
			if !validID(item.ID) || item.Revision < 1 || verified[item.ID] {
				return invalid()
			}
			verified[item.ID] = true
			var revision int
			err := tx.QueryRowContext(ctx, "SELECT revision FROM contacts WHERE id=?", item.ID).Scan(&revision)
			if errors.Is(err, sql.ErrNoRows) || (err == nil && revision != item.Revision) {
				return unavailable()
			}
			if err != nil {
				return err
			}
		}
		for _, item := range batch.Entries {
			if batch.Operation == "delete" {
				if _, err := tx.ExecContext(ctx, "UPDATE contacts SET revision=revision+1 WHERE organization=?", item.ID); err != nil {
					return err
				}
				if err := changed(tx.ExecContext(ctx, "DELETE FROM contacts WHERE id=?", item.ID)); err != nil {
					return err
				}
				continue
			}
			if err := changed(tx.ExecContext(ctx, `UPDATE contacts SET revision=revision+1,updated=?,
 favorite=CASE ? WHEN 'favorite' THEN 1 WHEN 'unfavorite' THEN 0 ELSE favorite END WHERE id=? AND revision=?`,
				time.Now().UnixMilli(), batch.Operation, item.ID, item.Revision)); err != nil {
				return err
			}
			var err error
			switch batch.Operation {
			case "group":
				_, err = tx.ExecContext(ctx, "INSERT INTO contact_memberships VALUES(?,?) ON CONFLICT DO NOTHING", item.ID, batch.Group)
			case "ungroup":
				_, err = tx.ExecContext(ctx, "DELETE FROM contact_memberships WHERE contact=? AND group_id=?", item.ID, batch.Group)
			}
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Store) SaveAvatar(ctx context.Context, ref EntryRef, encoded string) error {
	if !validID(ref.ID) || ref.Revision < 1 {
		return invalid()
	}
	image, err := decodeAvatar(encoded)
	if err != nil {
		return err
	}
	return changed(s.db.ExecContext(ctx, "UPDATE contacts SET avatar=?,revision=revision+1,updated=? WHERE id=? AND revision=?",
		image, time.Now().UnixMilli(), ref.ID, ref.Revision))
}

func decodeAvatar(encoded string) ([]byte, error) {
	if len(encoded) > base64.StdEncoding.EncodedLen(maxAvatar) {
		return nil, invalid()
	}
	if encoded == "" {
		return nil, nil
	}
	image, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, invalid()
	}
	config, err := jpeg.DecodeConfig(bytes.NewReader(image))
	if err != nil || len(image) > maxAvatar || config.Width > 128 || config.Height > 128 {
		return nil, invalid()
	}
	if _, err := jpeg.Decode(bytes.NewReader(image)); err != nil {
		return nil, invalid()
	}
	return image, nil
}

func (s *Store) Duplicates(ctx context.Context, id string) ([]Summary, error) {
	if !validID(id) {
		return nil, invalid()
	}
	rows, err := s.db.QueryContext(ctx, `SELECT `+summaryColumns+`
 FROM contacts c JOIN contacts d ON d.id=? AND d.id<>c.id AND d.kind=c.kind
 LEFT JOIN contacts o ON o.id=c.organization
 WHERE c.name_key=d.name_key OR EXISTS(
   SELECT 1 FROM contact_channels a JOIN contact_channels b USING(kind,normalized)
   WHERE a.contact=c.id AND b.contact=d.id AND a.kind IN('email','phone'))
 ORDER BY c.name_key,c.id LIMIT 24`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []Summary{}
	for rows.Next() {
		var item Summary
		if err := scanSummary(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) Merge(ctx context.Context, keep, remove EntryRef) error {
	if keep.ID == remove.ID || !validID(keep.ID) || !validID(remove.ID) || keep.Revision < 1 || remove.Revision < 1 {
		return invalid()
	}
	return local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		target, err := readContact(ctx, tx, keep.ID)
		if err != nil {
			return err
		}
		source, err := readContact(ctx, tx, remove.ID)
		if err != nil {
			return err
		}
		if target == nil || source == nil || target.ID != keep.ID || source.ID != remove.ID ||
			target.Revision != keep.Revision || source.Revision != remove.Revision || target.Kind != source.Kind {
			return unavailable()
		}
		for _, pair := range []struct {
			target *string
			source string
		}{{&target.Organization, source.Organization}, {&target.JobTitle, source.JobTitle}, {&target.Address, source.Address},
			{&target.Birthday, source.Birthday}, {&target.Notes, source.Notes}} {
			if *pair.target == "" {
				*pair.target = pair.source
			}
		}
		for _, channel := range source.Channels {
			if !slices.ContainsFunc(target.Channels, func(current ContactChannel) bool {
				return current.Kind == channel.Kind && normalizedChannel(current) == normalizedChannel(channel)
			}) {
				target.Channels = append(target.Channels, channel)
			}
		}
		for _, group := range source.Groups {
			if !slices.Contains(target.Groups, group) {
				target.Groups = append(target.Groups, group)
			}
		}
		target.Favorite = target.Favorite || source.Favorite
		target.Avatar = ""
		if err := saveContact(ctx, tx, *target); err != nil {
			return err
		}
		for _, statement := range []string{
			"UPDATE contacts SET avatar=coalesce(avatar,(SELECT avatar FROM contacts WHERE id=?2)) WHERE id=?1",
			"UPDATE contacts SET organization=?1,revision=revision+1 WHERE organization=?2",
			"UPDATE contact_aliases SET contact=?1 WHERE contact=?2",
			"INSERT INTO contact_aliases(old_id,contact) VALUES(?2,?1)",
		} {
			if _, err := tx.ExecContext(ctx, statement, keep.ID, remove.ID); err != nil {
				return err
			}
		}
		return changed(tx.ExecContext(ctx, "DELETE FROM contacts WHERE id=? AND revision=?", remove.ID, remove.Revision))
	})
}

type Recipient struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

const recipientLimit = 16

func validEmail(email string) bool {
	address, err := mail.ParseAddress(email)
	return textOK(email, 160) && err == nil && address.Address == email && address.Name == ""
}

func (s *Store) Recipients(ctx context.Context, search string, exact bool) ([]Recipient, error) {
	search = strings.ToLower(strings.TrimSpace(search))
	if !textOK(search, 192) || (exact && !validEmail(search)) {
		return nil, invalid()
	}
	items := []Recipient{}
	if search == "" {
		return items, nil
	}
	var conditions []string
	var args []any
	if exact {
		conditions = []string{"e.normalized=?"}
		args = []any{search}
	} else {
		for _, term := range strings.Fields(search) {
			conditions = append(conditions, "(instr(c.name_key,?)>0 OR instr(e.normalized,?)>0)")
			args = append(args, term, term)
		}
	}
	rows, err := s.db.QueryContext(ctx, `SELECT c.id,c.name,e.value FROM contacts c JOIN contact_channels e ON e.contact=c.id
 WHERE e.kind='email' AND `+strings.Join(conditions, " AND ")+" ORDER BY c.name_key,c.id,e.position", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := make(map[string]bool)
	for len(items) < recipientLimit && rows.Next() {
		var item Recipient
		if err := rows.Scan(&item.ID, &item.Name, &item.Email); err != nil {
			return nil, err
		}
		email := strings.ToLower(item.Email)
		key:=email
		if exact {key=item.ID+"\x00"+email}
		if !validEmail(item.Email) || seen[key] {
			continue
		}
		seen[key] = true
		items = append(items, item)
	}
	return items, rows.Err()
}

func (s *Store) AddSender(ctx context.Context, name, email string) (string, error) {
	if !validEmail(email) || !textOK(name, 192) {
		return "", invalid()
	}
	if strings.TrimSpace(name) == "" {
		name = email
	}
	var id string
	err := local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
		var count int
		err := tx.QueryRowContext(ctx, `SELECT COUNT(DISTINCT contact),COALESCE(MIN(contact),'') FROM contact_channels WHERE kind='email' AND normalized=?`,
			strings.ToLower(email)).Scan(&count,&id)
		if err!=nil{return err}
		if count>1{return invalid()}
		if count==1{return nil}
		id = newID()
		return saveContact(ctx, tx, Contact{ID: id, Kind: Person, Name: name, Channels: []ContactChannel{{Kind: "email", Value: email}}})
	})
	return id, err
}

package backend

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct{ db *sql.DB }

const schema = `
CREATE TABLE contacts (
 id TEXT PRIMARY KEY, kind TEXT NOT NULL CHECK(kind IN ('person','organization')),
 name TEXT NOT NULL, name_key TEXT NOT NULL,
 organization TEXT REFERENCES contacts(id) ON DELETE SET NULL,
 job_title TEXT NOT NULL, address TEXT NOT NULL, birthday TEXT NOT NULL, notes TEXT NOT NULL,
 favorite INTEGER NOT NULL, revision INTEGER NOT NULL, updated INTEGER NOT NULL, search TEXT NOT NULL, avatar BLOB
);
CREATE INDEX contacts_name ON contacts(name_key,id);
CREATE INDEX contacts_updated ON contacts(updated DESC,id DESC);
CREATE INDEX contacts_organization ON contacts(organization);
CREATE TABLE contact_channels (
 contact TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
 position INTEGER NOT NULL, kind TEXT NOT NULL, value TEXT NOT NULL, normalized TEXT NOT NULL,
 PRIMARY KEY(contact,kind,normalized)
);
CREATE INDEX contact_channels_lookup ON contact_channels(kind,normalized,contact);
CREATE TABLE contact_groups (id TEXT PRIMARY KEY, name TEXT NOT NULL, name_key TEXT NOT NULL UNIQUE, revision INTEGER NOT NULL);
CREATE TABLE contact_memberships (
 contact TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
 group_id TEXT NOT NULL REFERENCES contact_groups(id) ON DELETE CASCADE,
 PRIMARY KEY(contact,group_id)
);
CREATE INDEX contact_memberships_group ON contact_memberships(group_id,contact);
CREATE TABLE contact_aliases(old_id TEXT PRIMARY KEY, contact TEXT NOT NULL REFERENCES contacts(id) ON DELETE CASCADE);
`

var migrations = []string{schema}

func Open(ctx context.Context, dir string) (*Store, error) {
	file := &url.URL{Scheme: "file", Path: filepath.Join(dir, "contacts.sqlite")}
	db, err := sql.Open("sqlite", file.String()+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(3000)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := os.Chmod(file.Path, 0600); err != nil {
		_ = db.Close()
		return nil, err
	}
	return &Store{db}, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version < 0 || version > len(migrations) {
		return errors.New("unsupported Contacts database version")
	}
	for _, migration := range migrations[version:] {
		if _, err := tx.ExecContext(ctx, migration); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "PRAGMA user_version = "+strconv.Itoa(len(migrations))); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) Close() error { return s.db.Close() }

type scanner interface{ Scan(...any) error }
type reader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func readContact(ctx context.Context, db reader, id string) (*Contact, error) {
	result := &Contact{Channels: []ContactChannel{}, Groups: []string{}}
	var avatar []byte
	err := db.QueryRowContext(ctx, `SELECT id,kind,name,coalesce(organization,''),job_title,address,birthday,notes,
 favorite,revision,avatar FROM contacts WHERE id=coalesce((SELECT contact FROM contact_aliases WHERE old_id=?),?)`, id, id).
		Scan(&result.ID, &result.Kind, &result.Name, &result.Organization, &result.JobTitle, &result.Address,
			&result.Birthday, &result.Notes, &result.Favorite, &result.Revision, &avatar)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	result.Avatar = base64.StdEncoding.EncodeToString(avatar)
	rows, err := db.QueryContext(ctx, "SELECT kind,value FROM contact_channels WHERE contact=? ORDER BY position", result.ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var channel ContactChannel
		if err := rows.Scan(&channel.Kind, &channel.Value); err != nil {
			rows.Close()
			return nil, err
		}
		result.Channels = append(result.Channels, channel)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows, err = db.QueryContext(ctx, "SELECT group_id FROM contact_memberships WHERE contact=? ORDER BY group_id", result.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var group string
		if err := rows.Scan(&group); err != nil {
			return nil, err
		}
		result.Groups = append(result.Groups, group)
	}
	return result, rows.Err()
}

func (s *Store) Contact(ctx context.Context, id string) (*Contact, error) {
	if !validID(id) {
		return nil, invalid()
	}
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	return readContact(ctx, tx, id)
}

func transaction(ctx context.Context, db *sql.DB, operate func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := operate(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func saveContact(ctx context.Context, tx *sql.Tx, contact Contact) error {
	if err := cleanContact(&contact); err != nil {
		return err
	}
	var organization any
	if contact.Organization != "" {
		var name string
		err := tx.QueryRowContext(ctx, "SELECT name FROM contacts WHERE id=? AND kind='organization'", contact.Organization).Scan(&name)
		if errors.Is(err, sql.ErrNoRows) {
			return invalid()
		}
		if err != nil {
			return err
		}
		organization = contact.Organization
	}
	parts := []string{contact.Name, contact.JobTitle, contact.Address, contact.Notes}
	for _, channel := range contact.Channels {
		parts = append(parts, channel.Value, normalizedChannel(channel))
	}
	args := []any{contact.ID, contact.Kind, contact.Name, strings.ToLower(contact.Name), organization, contact.JobTitle,
		contact.Address, contact.Birthday, contact.Notes, contact.Favorite, time.Now().UnixMilli(), strings.ToLower(strings.Join(parts, " "))}
	if contact.Revision == 0 {
		result, err := tx.ExecContext(ctx, `INSERT INTO contacts(id,kind,name,name_key,organization,job_title,address,birthday,notes,favorite,updated,search,revision)
 VALUES(?,?,?,?,?,?,?,?,?,?,?,?,1) ON CONFLICT(id) DO NOTHING`, args...)
		if err := changed(result, err); err != nil {
			return err
		}
	} else {
		result, err := tx.ExecContext(ctx, `UPDATE contacts SET name=?,name_key=?,organization=?,job_title=?,address=?,birthday=?,
 notes=?,favorite=?,updated=?,search=?,revision=revision+1 WHERE id=? AND kind=? AND revision=?`, append(args[2:], contact.ID, contact.Kind, contact.Revision)...)
		if err := changed(result, err); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM contact_channels WHERE contact=?", contact.ID); err != nil {
		return err
	}
	for i, channel := range contact.Channels {
		if _, err := tx.ExecContext(ctx, "INSERT INTO contact_channels VALUES(?,?,?,?,?)", contact.ID, i, channel.Kind, channel.Value, normalizedChannel(channel)); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM contact_memberships WHERE contact=?", contact.ID); err != nil {
		return err
	}
	for _, group := range contact.Groups {
		if _, err := tx.ExecContext(ctx, "INSERT INTO contact_memberships VALUES(?,?) ON CONFLICT DO NOTHING", contact.ID, group); err != nil {
			return err
		}
	}
	return nil
}

func changed(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return unavailable()
	}
	return nil
}

func (s *Store) Save(ctx context.Context, contact Contact) error {
	return transaction(ctx, s.db, func(tx *sql.Tx) error { return saveContact(ctx, tx, contact) })
}

const summaryColumns = `c.id,c.kind,c.name,coalesce(o.name,''),c.job_title,c.favorite,c.revision,
 coalesce((SELECT value FROM contact_channels WHERE contact=c.id AND kind='email' ORDER BY position LIMIT 1),''),
 coalesce((SELECT value FROM contact_channels WHERE contact=c.id AND kind='phone' ORDER BY position LIMIT 1),'')`

func scanSummary(row scanner, item *Summary, extra ...any) error {
	return row.Scan(append([]any{&item.ID, &item.Kind, &item.Name, &item.Organization, &item.JobTitle,
		&item.Favorite, &item.Revision, &item.Email, &item.Phone}, extra...)...)
}

type cursor struct {
	Name    string `json:"n"`
	Updated int64  `json:"u"`
	ID      string `json:"i"`
}

func (s *Store) List(ctx context.Context, request ListRequest) (Page, error) {
	page := Page{Items: []Summary{}}
	if !textOK(request.Search, 192) || len(request.After) > 512 ||
		(request.Kind != "" && request.Kind != Person && request.Kind != Organization) ||
		(request.Group != "" && !validID(request.Group)) {
		return page, invalid()
	}
	conditions := []string{"1=1"}
	args := []any{}
	add := func(condition string, values ...any) {
		conditions = append(conditions, condition)
		args = append(args, values...)
	}
	for _, term := range strings.Fields(strings.ToLower(request.Search)) {
		add("instr(c.search,?)>0 OR instr(coalesce(o.name_key,''),?)>0", term, term)
	}
	if request.Kind != "" {
		add("c.kind=?", request.Kind)
	}
	if request.Favorite {
		add("c.favorite=1")
	}
	if request.Group != "" {
		add("EXISTS(SELECT 1 FROM contact_memberships WHERE contact=c.id AND group_id=?)", request.Group)
	}
	var next cursor
	if request.After != "" {
		raw, err := base64.RawURLEncoding.DecodeString(request.After)
		if err != nil || json.Unmarshal(raw, &next) != nil || !validID(next.ID) {
			return page, invalid()
		}
	}
	order := "c.name_key,c.id"
	switch request.Sort {
	case "", "name":
		if next.ID != "" {
			add("(c.name_key,c.id)>(?,?)", next.Name, next.ID)
		}
	case "reverse":
		order = "c.name_key DESC,c.id DESC"
		if next.ID != "" {
			add("(c.name_key,c.id)<(?,?)", next.Name, next.ID)
		}
	case "updated":
		order = "c.updated DESC,c.id DESC"
		if next.ID != "" {
			add("(c.updated,c.id)<(?,?)", next.Updated, next.ID)
		}
	default:
		return page, invalid()
	}
	rows, err := s.db.QueryContext(ctx, "SELECT "+summaryColumns+",c.name_key,c.updated FROM contacts c LEFT JOIN contacts o ON o.id=c.organization WHERE ("+
		strings.Join(conditions, ") AND (")+") ORDER BY "+order+" LIMIT ?", append(args, pageSize+1)...)
	if err != nil {
		return page, err
	}
	defer rows.Close()
	for rows.Next() {
		if len(page.Items) == pageSize {
			raw, _ := json.Marshal(next)
			page.Next = base64.RawURLEncoding.EncodeToString(raw)
			break
		}
		var item Summary
		if err := scanSummary(rows, &item, &next.Name, &next.Updated); err != nil {
			return page, err
		}
		next.ID = item.ID
		page.Items = append(page.Items, item)
	}
	return page, rows.Err()
}

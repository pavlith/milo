package data

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	dataapi "github.com/pavlith/milo/sdk/go/data"
)

const pluginSchemaMigration = `
CREATE TABLE data_plugin_schemas (
 owner TEXT NOT NULL,
 namespace TEXT NOT NULL,
 collection_id TEXT NOT NULL UNIQUE,
 version INTEGER NOT NULL CHECK(version>0),
 fingerprint TEXT NOT NULL,
 PRIMARY KEY(owner,namespace),
 FOREIGN KEY(owner,collection_id) REFERENCES data_collections(owner,id) ON DELETE RESTRICT
);`

var pluginNamespace = regexp.MustCompile("^[a-z][a-z0-9_-]{0,62}$")

func ValidatePluginSchemas(declarations []dataapi.Declaration) error {
	if len(declarations) > MaxTransactionCollections {
		return ErrInvalid
	}
	names := map[string]bool{}
	namespaces := map[string]bool{}
	for _, d := range declarations {
		name, ok := normalizedName(d.Name)
		if !ok || name != d.Name || names[strings.ToLower(name)] ||
			!pluginNamespace.MatchString(d.Namespace) || namespaces[d.Namespace] ||
			d.Version < 1 || d.Version > 1<<31-1 || len(d.Fields) == 0 {
			return ErrInvalid
		}
		names[strings.ToLower(name)] = true
		namespaces[d.Namespace] = true
		fields, err := validatedFields(d.Fields)
		if err != nil {
			return err
		}
		if err := validateIndexes(fields, d.Indexes); err != nil {
			return err
		}
	}
	return nil
}

// Collection IDs are globally unique in the existing catalog. Only a trusted
// session supplies owner, so two plugins can use the same local namespace.
func pluginCollectionID(owner, namespace string) string {
	digest := sha256.Sum256([]byte("milo.plugin.collection/v1\x00" + owner + "\x00" + namespace))
	return hex.EncodeToString(digest[:16])
}

func (s *Service) RegisterPluginSchemas(ctx context.Context, owner string, declarations []dataapi.Declaration) error {
	if !validOwner(owner) || owner == "milo" || strings.HasPrefix(owner, "milo.") || len(declarations) == 0 {
		return ErrInvalid
	}
	if err := ValidatePluginSchemas(declarations); err != nil {
		return err
	}
	return s.packageTransaction(ctx, false, func(scoped *Service, tx *sql.Tx) error {
		scoped.registering = true
		for _, d := range declarations {
			if err := scoped.registerPluginSchema(ctx, tx, owner, d); err != nil {
				return err
			}
		}
		return nil
	})
}

func (s *Service) registerPluginSchema(ctx context.Context, tx *sql.Tx, owner string, d dataapi.Declaration) error {
	id := pluginCollectionID(owner, d.Namespace)
	raw, err := json.Marshal(d)
	if err != nil {
		return ErrInvalid
	}
	digest := sha256.Sum256(raw)
	fingerprint := hex.EncodeToString(digest[:])
	var version int
	var previous, storedID string
	err = tx.QueryRowContext(ctx, "SELECT version,fingerprint,collection_id FROM data_plugin_schemas WHERE owner=? AND namespace=?", owner, d.Namespace).Scan(&version, &previous, &storedID)
	var collection Collection
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if d.Version != 1 {
			return ErrRevision
		}
		collection, err = s.CreateCollection(ctx, owner, id, d.Name)
	case err != nil:
		return err
	case storedID != id:
		return ErrConflict
	case version == d.Version:
		if previous != fingerprint {
			return ErrRevision
		}
		return nil
	case version+1 != d.Version:
		return ErrRevision
	default:
		collection, err = collectionInTx(ctx, tx, owner, id)
		if err == nil && collection.Name != d.Name {
			collection, err = s.UpdateCollection(ctx, owner, id, collection.Revision, d.Name, false)
		}
	}
	if err != nil {
		return err
	}
	schema, err := s.ReplaceSchema(ctx, owner, id, collection.Revision, "", d.Fields)
	if err != nil {
		return err
	}
	if len(d.Indexes) > 0 || version > 0 {
		if _, err := s.ReplaceIndexes(ctx, owner, id, schema.Collection.Revision, d.Indexes); err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO data_plugin_schemas(owner,namespace,collection_id,version,fingerprint) VALUES(?,?,?,?,?)
 ON CONFLICT(owner,namespace) DO UPDATE SET version=excluded.version,fingerprint=excluded.fingerprint`, owner, d.Namespace, id, d.Version, fingerprint)
	return err
}

func (s *Service) ResolvePluginSchema(ctx context.Context, owner, namespace string) (dataapi.Registration, error) {
	var result dataapi.Registration
	if !validOwner(owner) || !pluginNamespace.MatchString(namespace) {
		return result, ErrInvalid
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running() {
		return result, ErrUnavailable
	}
	err := s.db.QueryRowContext(ctx, `SELECT p.namespace,p.version,p.collection_id,c.revision FROM data_plugin_schemas p
 JOIN data_collections c ON c.owner=p.owner AND c.id=p.collection_id WHERE p.owner=? AND p.namespace=?`, owner, namespace).Scan(&result.Namespace, &result.Version, &result.CollectionID, &result.Revision)
	if errors.Is(err, sql.ErrNoRows) {
		return result, ErrNotFound
	}
	return result, err
}

func (s *Service) editableSchema(ctx context.Context, tx *sql.Tx, owner, id string) error {
	if s.registering {
		return nil
	}
	var registered bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM data_plugin_schemas WHERE owner=? AND collection_id=?)", owner, id).Scan(&registered); err != nil {
		return err
	}
	if registered {
		return ErrPermission
	}
	return nil
}

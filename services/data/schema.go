package data

// Catalog IDs are stable and independent of display names. Owner is a trusted
// host identity; it is never supplied directly by an untrusted frontend.
// No physical dynamic record tables are created in this foundation stage.
const schema = `
CREATE TABLE data_collections (
 id TEXT PRIMARY KEY NOT NULL,
 owner TEXT NOT NULL,
 name TEXT NOT NULL,
 name_key TEXT NOT NULL,
 revision INTEGER NOT NULL CHECK(revision > 0),
 created INTEGER NOT NULL,
 updated INTEGER NOT NULL,
 UNIQUE(owner, name_key)
);
CREATE INDEX data_collections_owner ON data_collections(owner,id);
`

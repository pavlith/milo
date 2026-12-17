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

const registryMigration = `
CREATE UNIQUE INDEX data_collections_owner_identity ON data_collections(owner,id);
CREATE TABLE data_groups (
 id TEXT PRIMARY KEY NOT NULL,
 owner TEXT NOT NULL,
 name TEXT NOT NULL,
 name_key TEXT NOT NULL,
 created INTEGER NOT NULL,
 UNIQUE(owner,id),
 UNIQUE(owner,name_key)
);
CREATE TABLE data_collection_groups (
 owner TEXT NOT NULL,
 collection_id TEXT PRIMARY KEY NOT NULL,
 group_id TEXT NOT NULL,
 FOREIGN KEY(owner,collection_id) REFERENCES data_collections(owner,id) ON DELETE CASCADE,
 FOREIGN KEY(owner,group_id) REFERENCES data_groups(owner,id)
);
CREATE INDEX data_collection_groups_lookup ON data_collection_groups(owner,group_id,collection_id);
CREATE TABLE data_fields (
 collection_id TEXT NOT NULL REFERENCES data_collections(id) ON DELETE CASCADE,
 id TEXT NOT NULL,
 name TEXT NOT NULL,
 name_key TEXT NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('text','number','checkbox','date','reference')),
 required INTEGER NOT NULL CHECK(required IN (0,1)),
 position INTEGER NOT NULL CHECK(position >= 0),
 PRIMARY KEY(collection_id,id),
 UNIQUE(collection_id,name_key),
 UNIQUE(collection_id,position)
);
`

const storageMigration = `
CREATE TABLE data_record_tables (
 collection_id TEXT PRIMARY KEY NOT NULL REFERENCES data_collections(id) ON DELETE RESTRICT
);
`

const fieldsMigration = `
CREATE TABLE data_fields_v4 (
 collection_id TEXT NOT NULL REFERENCES data_collections(id) ON DELETE CASCADE,
 id TEXT NOT NULL,
 name TEXT NOT NULL,
 name_key TEXT NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('text','number','checkbox','date','reference','longtext','datetime','email','phone','select','multiselect','currency','json','color','location','file','multifile')),
 required INTEGER NOT NULL CHECK(required IN (0,1)),
 position INTEGER NOT NULL CHECK(position >= 0),
 options TEXT NOT NULL DEFAULT 'null' CHECK(json_valid(options)),
 PRIMARY KEY(collection_id,id),
 UNIQUE(collection_id,name_key),
 UNIQUE(collection_id,position)
);
INSERT INTO data_fields_v4(collection_id,id,name,name_key,kind,required,position)
 SELECT collection_id,id,name,name_key,kind,required,position FROM data_fields;
DROP TABLE data_fields;
ALTER TABLE data_fields_v4 RENAME TO data_fields;
`

const indexMigration = `
CREATE TABLE data_indexes (
 collection_id TEXT NOT NULL REFERENCES data_collections(id) ON DELETE CASCADE,
 id TEXT NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('normal','unique','fts')),
 fields TEXT NOT NULL CHECK(json_valid(fields)),
 PRIMARY KEY(collection_id,id)
);
`

const transactionMigration = `
CREATE TABLE data_record_tombstones (
 collection_id TEXT NOT NULL REFERENCES data_collections(id) ON DELETE CASCADE,
 record_id TEXT NOT NULL,
 revision INTEGER NOT NULL CHECK(revision>0),
 deleted INTEGER NOT NULL,
 PRIMARY KEY(collection_id,record_id)
);
`

const relationMigration = `
CREATE TABLE data_relations (
 owner TEXT NOT NULL,
 collection_id TEXT NOT NULL,
 record_id TEXT NOT NULL,
 field_id TEXT NOT NULL,
 position INTEGER NOT NULL CHECK(position>=0),
 target TEXT NOT NULL,
 PRIMARY KEY(collection_id,record_id,field_id,position),
 FOREIGN KEY(owner,collection_id) REFERENCES data_collections(owner,id) ON DELETE CASCADE
);
CREATE INDEX data_relations_target ON data_relations(owner,target,collection_id,record_id,field_id,position);
CREATE TABLE data_relation_state(id INTEGER PRIMARY KEY CHECK(id=1));
`

const computedMigration = `
CREATE TABLE data_computed (
 collection_id TEXT NOT NULL REFERENCES data_collections(id) ON DELETE CASCADE,
 id TEXT NOT NULL,
 definition TEXT NOT NULL CHECK(json_valid(definition)),
 PRIMARY KEY(collection_id,id)
);
`

const activityMigration = `
CREATE TABLE data_changes (
 sequence INTEGER PRIMARY KEY AUTOINCREMENT,
 owner TEXT NOT NULL,
 transaction_id TEXT NOT NULL,
 collection_id TEXT NOT NULL,
 record_id TEXT NOT NULL,
 kind TEXT NOT NULL,
 revision INTEGER NOT NULL CHECK(revision>0),
 at INTEGER NOT NULL,
 fields TEXT NOT NULL CHECK(json_valid(fields))
);
CREATE INDEX data_changes_owner ON data_changes(owner,sequence);
CREATE INDEX data_changes_collection ON data_changes(owner,collection_id,sequence);
CREATE INDEX data_changes_record ON data_changes(owner,collection_id,record_id,sequence);
`

const viewsMigration = `
CREATE TABLE data_views (
 collection_id TEXT NOT NULL REFERENCES data_collections(id) ON DELETE CASCADE,
 id TEXT NOT NULL,
 position INTEGER NOT NULL CHECK(position>=0),
 definition TEXT NOT NULL CHECK(json_valid(definition)),
 PRIMARY KEY(collection_id,id),
 UNIQUE(collection_id,position)
);
`

const catalogLifecycleMigration = `
ALTER TABLE data_collections ADD COLUMN archived INTEGER NOT NULL DEFAULT 0 CHECK(archived IN (0,1));
CREATE TABLE data_collection_tombstones(id TEXT PRIMARY KEY NOT NULL, owner TEXT NOT NULL, deleted INTEGER NOT NULL);
`

const fieldConfigurationMigration = `
ALTER TABLE data_fields ADD COLUMN configuration TEXT NOT NULL DEFAULT '{}' CHECK(json_valid(configuration));
`

const feedMigration = `
ALTER TABLE data_changes ADD COLUMN actor TEXT NOT NULL DEFAULT '';
CREATE TABLE data_consumers(owner TEXT NOT NULL,id TEXT NOT NULL,sequence INTEGER NOT NULL CHECK(sequence>=0),updated INTEGER NOT NULL,PRIMARY KEY(owner,id));
CREATE TABLE data_retention(owner TEXT PRIMARY KEY NOT NULL,pruned_through INTEGER NOT NULL CHECK(pruned_through>=0));
`

const expressionMigration = `
UPDATE data_computed SET definition=json_remove(json_set(definition,'$.expression',json_object(
 'op',json_extract(definition,'$.operation'),
 'args',json_array(json_object('op','field','fieldId',json_extract(definition,'$.fields[0]')),json_object('op','field','fieldId',json_extract(definition,'$.fields[1]')))
)), '$.operation','$.fields')
WHERE json_extract(definition,'$.kind')='formula' AND json_type(definition,'$.expression') IS NULL;
`

const extendedFieldsMigration = `
CREATE TABLE data_fields_v15 (
 collection_id TEXT NOT NULL REFERENCES data_collections(id) ON DELETE CASCADE,
 id TEXT NOT NULL, name TEXT NOT NULL, name_key TEXT NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('text','number','checkbox','date','reference','longtext','datetime','email','phone','select','multiselect','currency','json','color','location','file','multifile','integer','duration','url','multireference')),
 required INTEGER NOT NULL CHECK(required IN (0,1)), position INTEGER NOT NULL CHECK(position>=0),
 options TEXT NOT NULL DEFAULT 'null' CHECK(json_valid(options)),
 configuration TEXT NOT NULL DEFAULT '{}' CHECK(json_valid(configuration)),
 PRIMARY KEY(collection_id,id), UNIQUE(collection_id,name_key), UNIQUE(collection_id,position)
);
INSERT INTO data_fields_v15 SELECT * FROM data_fields;
DROP TABLE data_fields;
ALTER TABLE data_fields_v15 RENAME TO data_fields;
`

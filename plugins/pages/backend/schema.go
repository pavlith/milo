package backend

import "github.com/pavlith/milo/sdk/go/data"

const baseline = schema + blockSchema + collectionSchema + recordSchema + collectionViewSchema + collectionLinkSchema + collectionRollupSchema + indexChangesSchema

// Keep the historical version numbers while removing the obsolete mirror
// triggers. The migration verifier reads the original v11/v12 tables first.
const removeCollectionMirror = `
DROP TRIGGER IF EXISTS data_collection_add;
DROP TRIGGER IF EXISTS data_collection_change;
DROP TRIGGER IF EXISTS data_property_add;
DROP TRIGGER IF EXISTS data_property_change;
`
const removeRecordMirror = `
DROP TRIGGER IF EXISTS data_record_add;
DROP TRIGGER IF EXISTS data_record_change;
DROP TRIGGER IF EXISTS data_cell_add;
DROP TRIGGER IF EXISTS data_cell_change;
DROP TRIGGER IF EXISTS data_cell_remove;
`
const retireMirror = removeCollectionMirror + removeRecordMirror + `
DROP TABLE IF EXISTS data_pending;
DROP TABLE IF EXISTS data_bindings;
`

func Schema() data.NativeSchema {
	return data.NativeSchema{
		Owner:      ID,
		Namespace:  "pages",
		LegacyFile: "plugins/data/" + ID + "/documents.sqlite",
		Tables: []string{
			"documents", "document_blocks", "page_tree", "page_recovery", "page_options",
			"collections", "collection_properties", "collection_records", "collection_cells",
			"collection_views", "collection_relations", "collection_record_links", "collection_rollups",
			"record_pages", "collection_templates", "sidebar_retired", "sidebar_trash", "sidebar_epoch",
			"favorite_epoch", "knowledge_index_epoch", "knowledge_resource_changes",
		},
		Baseline: baseline,
		Initial: []string{
			treeSchema, blockKindSchema, pageExperienceSchema, recordPageSchema,
			recordKnowledgeSchema, templateSchema, recordProjectionSchema, canonicalRecordIndexSchema,
			sidebarSchema, removeCollectionMirror, removeRecordMirror,
		},
		Migrations: []string{retireMirror},
	}
}

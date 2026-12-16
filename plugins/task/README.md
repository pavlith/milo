# My Tasks: domain storage

The task plugin owns its SQLite database. The Workbench and plugin SDK remain
domain-independent. The schema is migrated by the existing SDK migration helper.

## Schema version 3

- Projects are independent entities with stable IDs and unique normalized names.
  Legacy case-insensitive project groups migrate into one project per key; the
  canonical spelling is selected deterministically. Tasks reference projects by
  ID. Projects remain present when their last task is removed.
- Status definitions have stable IDs, semantic categories, ordering, color and a
  default flag. The existing todo, doing and done identifiers are preserved.
- Task IDs, revision counters, parent relationships, dates, notes, priorities,
  update timestamps, search normalization and directory preferences survive the
  migration. The old database is not readable by versions that only support
  schema version 2; back up the database before upgrading if rollback is needed.

## Compatible API

The existing editor still writes the project name through the save action.
Project creation and task saving use one transaction. Task responses now also
include projectId (read-only at this stage). List requests can filter by projectId
or by the existing project name. The projects query remains compatible.

The new projectCatalog and statusCatalog queries expose stable project identities
and status definitions. The current UI intentionally keeps the existing three
status choices. Project editing, custom status editing, labels and manual
ordering are subsequent steps; no new dependencies or SDK changes are required.

## Verification

Migration and catalog regression tests are in backend/domain_test.go. Run
`cd plugins/task && go test ./...` with the repository's Go toolchain and
`task task:package` from the root to check the plugin package.

## Catalog management

Desktop Task settings now manage projects and custom workflow statuses. Project
renames preserve identity and increment revisions of linked tasks, so an old
editor cannot recreate a renamed project. Only empty projects and unused custom
statuses may be deleted. System status IDs and the default todo status remain
protected. Custom statuses have a name and a semantic category; new ones are
appended in order (maximum 64 total). List, board, editor, inspector and sidebar
read the status catalog. Android-specific settings work remains frozen.

## Schema version 4: labels

Labels have stable IDs, unique normalized names and six palette colors. Task
assignments use a many-to-many table with cascading task deletion and restricted
label deletion. Saving a task and its label assignments is atomic and revision
checked. Omitted labelIds preserve assignments; an explicit empty list clears
them. List requests accept labelId (one label at a time). The desktop settings
manage labels, and shared list, board and editor display or assign them. The
Inspector displays assigned labels. Limits: 200 labels, 32 per task.

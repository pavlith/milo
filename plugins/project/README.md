# Projects: domain storage

The Projects plugin owns its SQLite database. The Workbench and plugin SDK remain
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

## Project API

Project creation is an explicit catalog action. Task writes and list filters
use only `projectId`, with an empty ID for no project. The display name
`project` is derived from the catalog and is not used to assign or create projects.
Text search can still match project names. Both Desktop and Android editors
use the same project catalog and stable IDs.

The projectCatalog and statusCatalog queries expose stable project identities
and status definitions.

## Verification

Migration and catalog regression tests are in backend/domain_test.go. Run
`cd plugins/project && go test ./...` with the repository's Go toolchain and
`task project:package` from the root to check the plugin package.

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

## Schema version 5: manual order

Tasks have a persistent global integer order. Migration initializes it by title
and ID; new tasks append. The manual list and board share this order. A move
uses revision-checked source and optional anchor references; it changes status
and order in one SQLite transaction. Column-end drops include unloaded cards.
The status selector alone preserves the global position. Reordering is disabled
when search, project, label or priority filters are active. Desktop Board uses
manual order by default unless the user chooses another sort; keyboard-accessible
move buttons are available in manual List and Board. Failed moves reload the
server order rather than persisting an optimistic local rearrangement.
The generic Board supports optional drag callbacks, not task-specific logic.

## Schema version 6: saved views

A named view stores its revision, stable project/status/label references, search,
priority, sort, layout and list grouping. The board remains grouped by status;
list grouping supports none, status, project and priority. A view is opened using
`view:<id>` in the existing browser editor. Changes are local until explicitly
saved; Save as new opens a separate view. Deleting a view never deletes tasks.
Foreign keys protect catalog entries referenced by a view from deletion.
Grouping is applied to loaded pages; grouped lists disable manual rearrangement. Views are limited to 200, names are
case-insensitively unique, and updates/deletes check revisions. Desktop only.

## Schema version 7: navigation scopes

Primary Sidebar uses the shared navigation components for All tasks, Today,
Upcoming, Overdue, Completed, Projects and Saved views. Old status browser
resources continue to resolve. Today is the local calendar day; Upcoming is
strictly future, Overdue is strictly past with a nonempty due date. All three
exclude completed and cancelled semantic status categories. Completed includes
all completed-category statuses, irrespective of due date. All tasks includes
all categories. Project resources use stable IDs and retain their scope on
filter reset. Saved views persist relative scope, not a calendar date. A new task
opened from a project or Today receives that default (project takes precedence
when both apply). Project management remains in Settings, and view creation
remains in the task list toolbar. Sidebar uses common persisted expansion,
selection and scroll state, refresh and feedback. Manual reordering is disabled
in scoped views. Scope is applied server-side before pagination.

## Compact task collection UX

Desktop list and board share CompactTask: concise status and priority menus,
label chips, due-date actions (today/clear), an overflow menu and a title context menu. Subtasks are identified
and can navigate to their parent. Selection
uses shared view components, is bounded to 64 loaded tasks and resets on filter
changes. The patch action changes status, priority or due date atomically with
revision checks, without rewriting notes or label assignments. Manual reordering
is disabled during selection. Quick add uses the existing save action and
inherits project (by stable ID), status, priority, label and Today defaults. Quick add is
hidden in search, Overdue and Upcoming rather than inventing a deadline.
Board exposes an optional generic columnActions snippet. Android-specific
presentation is unchanged. No schema migration or new dependency is required.

## Hierarchy, collapsible groups and board totals

The desktop flat list offers an optional tree mode when no filters or grouping
are active. Roots and each expanded parent use separate cursor pages. The
child count is computed from SQLite, and collapsed branches do not query or
render their descendants. Filtered lists remain flat so matching descendants
cannot disappear behind nonmatching parents. Tree mode disables bulk selection
and manual drag ordering; each visible row retains its own property actions.
Group sections in grouped lists are collapsible and display loaded counts,
not implied totals. Collapsing a group clears selection. Bulk edits resolve only currently visible loaded rows. Board totals use the
same server predicates as List, before cursor pagination; an unloaded column
with matching tasks is distinguished from an empty one. The board still uses
global page loading, not independent column cursors. No schema change.

## Task document and Inspector

The desktop editor separates title/notes from a responsive properties section
inside the document surface. Status, priority, project, date and searchable
label choices are edited in the same draft and saved together. The projectId field is the sole assignment contract, including an empty
string to clear the project.
The editor subscribes to data changes and host refresh. Clean drafts reload;
dirty drafts are preserved and revision conflicts block saving until discard.
A once-saved new-task editor does not recreate a deleted task on refresh.
The existing Secondary Sidebar Inspector displays only saved values, including
parent, child count, updated time, labels and notes. There is no second editable
sidebar or competing save path. No migration or SDK change; mobile retains
the existing form presentation.

## Schema version 8: relations and linked resources

Task edges have independent identities. A directed blocks edge is shown as
blockedBy from its target; related is symmetric and canonicalized. A recursive
query rejects dependency cycles. Self links, duplicate edges and more than
64 incident links per task are rejected. Deleting a task cascades its edges
and resource references, not other tasks or resources. Relations are edited
only after saving the current task draft and do not rewrite task revisions.

External links contain a canonical resource URI and a short cached title, not a
copy of a resource (schema version 9 below). Task uses the shared versioned
milo.resource.references v1 capability with explicit owner/type selection. The providers validate
search/open and return host-routed actions. Mail searches local subjects/senders,
uses local message row identity and resolves the current folder on open; remote
moves/resync can invalidate a row. Drive searches local entries only, not cloud
accounts. Deleted or inactive resources produce an unavailable error and the
link can be removed. No cross-plugin SQL or raw cross-plugin action invocation.
Inspector displays links read-only. The Android presentation is unchanged.

Provider regression tests cover Mail local-row moves and deletion, and Drive rename and ancestor trash visibility.

## Schema version 9: canonical resource references

External links use the single relation kind references and store target_uri
as a canonical milo://owner/type/id address. The one-time transactional migration
converts the three previous link kinds without changing IDs, titles or tasks.
The API accepts no old kind aliases. A reference is an inert identity, not a
grant, and provider-specific existence and authorization remain live checks.
The store accepts any syntactically valid ResourceRef other than a self link;
the current picker/open support is still limited to declared providers.
Knowledge projects the URI directly, without a provider-kind mapping or
cached title. Task dependencies retain their own cycle and symmetry rules.
Migration, duplicate, self-link, cascade and snapshot tests are included;
full build and native acceptance remain pending.

LC08c.2 adds document, block (exact ID or URI), collection and record choices
to the relation picker through the same shared peer capability. Saved links
use the existing references predicate and canonical URI; no task migration.

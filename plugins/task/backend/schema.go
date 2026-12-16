package backend

// Keep the first two migrations unchanged: existing installations have already
// applied them. Project names used to be grouped by the Go-normalized key.
const preferencesSchema = `CREATE TABLE directory_preferences (id INTEGER PRIMARY KEY CHECK(id=1), layout TEXT NOT NULL);`

const domainSchema = `
CREATE TABLE projects(
 id TEXT PRIMARY KEY, name TEXT NOT NULL, name_key TEXT NOT NULL UNIQUE
);
INSERT INTO projects(id,name,name_key)
 SELECT lower(hex(randomblob(16))),min(project),project_key
 FROM tasks WHERE project_key<>'' GROUP BY project_key;

CREATE TABLE task_statuses(
 id TEXT PRIMARY KEY, name TEXT NOT NULL,
 category TEXT NOT NULL CHECK(category IN ('backlog','unstarted','started','completed','cancelled')),
 position INTEGER NOT NULL UNIQUE, color TEXT NOT NULL DEFAULT '',
 is_default INTEGER NOT NULL CHECK(is_default IN (0,1))
);
CREATE UNIQUE INDEX task_statuses_default ON task_statuses(is_default) WHERE is_default=1;
INSERT INTO task_statuses(id,name,category,position,is_default) VALUES
 ('todo','Todo','unstarted',0,1),
 ('doing','In progress','started',1,0),
 ('done','Done','completed',2,0);

CREATE TABLE tasks_next(
 id TEXT PRIMARY KEY, parent TEXT REFERENCES tasks_next(id) ON DELETE SET NULL,
 title TEXT NOT NULL, title_key TEXT NOT NULL, notes TEXT NOT NULL,
 project_id TEXT REFERENCES projects(id) ON DELETE SET NULL,
 status TEXT NOT NULL REFERENCES task_statuses(id),
 priority TEXT NOT NULL CHECK(priority IN ('low','normal','high')),
 due TEXT NOT NULL, search TEXT NOT NULL, revision INTEGER NOT NULL, updated INTEGER NOT NULL
);
-- The old search value ends with a space and the already normalized project key.
-- Preserve Unicode normalization of the title and notes instead of SQLite lower().
INSERT INTO tasks_next(id,parent,title,title_key,notes,project_id,status,priority,due,search,revision,updated)
 SELECT t.id,t.parent,t.title,t.title_key,t.notes,p.id,t.status,t.priority,t.due,
 substr(t.search,1,length(t.search)-length(t.project_key)-1),t.revision,t.updated
 FROM tasks t LEFT JOIN projects p ON p.name_key=t.project_key;
DROP TABLE tasks;
ALTER TABLE tasks_next RENAME TO tasks;
CREATE INDEX tasks_title ON tasks(title_key,id);
CREATE INDEX tasks_due ON tasks(due,id);
CREATE INDEX tasks_parent ON tasks(parent);
CREATE INDEX tasks_project ON tasks(project_id,status,title_key);
CREATE INDEX tasks_status ON tasks(status,title_key,id);
`

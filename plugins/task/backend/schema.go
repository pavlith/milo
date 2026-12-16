package backend

const schema = `
CREATE TABLE directory_preferences (id INTEGER PRIMARY KEY CHECK(id=1), layout TEXT NOT NULL);
CREATE TABLE projects(
 id TEXT PRIMARY KEY, name TEXT NOT NULL, name_key TEXT NOT NULL UNIQUE
);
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

CREATE TABLE tasks(
 id TEXT PRIMARY KEY, parent TEXT REFERENCES tasks(id) ON DELETE SET NULL,
 title TEXT NOT NULL, title_key TEXT NOT NULL, notes TEXT NOT NULL,
 project_id TEXT REFERENCES projects(id) ON DELETE SET NULL,
 status TEXT NOT NULL REFERENCES task_statuses(id),
 priority TEXT NOT NULL CHECK(priority IN ('low','normal','high')),
 due TEXT NOT NULL, search TEXT NOT NULL, revision INTEGER NOT NULL, updated INTEGER NOT NULL,
 sort_order INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX tasks_title ON tasks(title_key,id);
CREATE INDEX tasks_due ON tasks(due,id);
CREATE INDEX tasks_parent ON tasks(parent);
CREATE INDEX tasks_project ON tasks(project_id,status,title_key);
CREATE INDEX tasks_status ON tasks(status,title_key,id);
CREATE INDEX tasks_order ON tasks(sort_order,id);
CREATE INDEX tasks_status_order ON tasks(status,sort_order,id);
`

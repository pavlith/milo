package knowledge

// Search documents are rebuildable projections. Resource triggers backfill
// titles and invalidate body content when the owning revision changes.
const searchSchema = `
CREATE TABLE search_documents (
 rowid INTEGER PRIMARY KEY,
 owner TEXT NOT NULL, type TEXT NOT NULL, id TEXT NOT NULL,
 title TEXT NOT NULL, revision TEXT NOT NULL, content TEXT NOT NULL DEFAULT '',
 partial INTEGER NOT NULL DEFAULT 0 CHECK(partial IN (0,1)),
 UNIQUE(owner,type,id),
 FOREIGN KEY(owner,type,id) REFERENCES resources(owner,type,id) ON DELETE CASCADE
);
CREATE VIRTUAL TABLE search_fts USING fts5(title, content, content='search_documents', content_rowid='rowid', tokenize='unicode61');
CREATE TRIGGER search_insert AFTER INSERT ON search_documents BEGIN
 INSERT INTO search_fts(rowid,title,content) VALUES(new.rowid,new.title,new.content);
END;
CREATE TRIGGER search_delete AFTER DELETE ON search_documents BEGIN
 INSERT INTO search_fts(search_fts,rowid,title,content) VALUES('delete',old.rowid,old.title,old.content);
END;
CREATE TRIGGER search_update AFTER UPDATE ON search_documents BEGIN
 INSERT INTO search_fts(search_fts,rowid,title,content) VALUES('delete',old.rowid,old.title,old.content);
 INSERT INTO search_fts(rowid,title,content) VALUES(new.rowid,new.title,new.content);
END;
CREATE TRIGGER resource_search_insert AFTER INSERT ON resources BEGIN
 INSERT INTO search_documents(owner,type,id,title,revision) VALUES(new.owner,new.type,new.id,new.title,new.revision);
END;
CREATE TRIGGER resource_search_update AFTER UPDATE OF title,revision ON resources BEGIN
 UPDATE search_documents SET title=new.title, revision=new.revision,
 content=CASE WHEN old.revision=new.revision AND old.revision<>'' THEN content ELSE '' END,
 partial=CASE WHEN old.revision=new.revision AND old.revision<>'' THEN partial ELSE 0 END
 WHERE owner=new.owner AND type=new.type AND id=new.id;
END;
INSERT INTO search_documents(owner,type,id,title,revision) SELECT owner,type,id,title,revision FROM resources;
`

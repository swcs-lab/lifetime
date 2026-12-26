# Rule: Mandatory `erd.dbml` Synchronization

Whenever any GORM model table, column, type, or relation is added, renamed, modified, or removed in `server/modules/*/model/`, **`erd.dbml` at the project root MUST be updated in the same change**.

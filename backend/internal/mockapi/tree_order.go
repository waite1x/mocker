package mockapi

import (
	"errors"
	"slices"
)

// Run after migration 6, which can rebuild mock_endpoints.
func (s *Store) migrateTreeOrder() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var done bool
	if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=7)").Scan(&done); err != nil || done {
		return err
	}
	for _, table := range []string{"mock_folders", "mock_endpoints"} {
		if _, err = tx.Exec("ALTER TABLE " + table + " ADD COLUMN tree_position INTEGER"); err != nil {
			return err
		}
	}
	if _, err = tx.Exec("INSERT INTO schema_migrations(version,applied_at) VALUES(7,?)", nowString()); err != nil {
		return err
	}
	return tx.Commit()
}

// Resolve siblings from the source in SQLite so stale or cross-project drops cannot reparent nodes.
func (s *Store) sortTreeNode(in TreeMoveInput) (bool, error) {
	invalid := errors.New("invalid tree move")
	if in.ID == in.TargetID || in.TargetID == "" || (in.Position != "before" && in.Position != "after") {
		return false, invalid
	}
	var table, siblings, fallback string
	switch in.Type {
	case "folder":
		table, siblings, fallback = "mock_folders", "n.parent_id IS src.parent_id AND n.parent_endpoint_id IS src.parent_endpoint_id", "n.name,n.rowid"
	case "endpoint":
		table, siblings, fallback = "mock_endpoints", "n.folder_id IS src.folder_id", "n.rowid"
	default:
		return false, invalid
	}
	tx, err := s.db.Begin()
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	rows, err := tx.Query("SELECT n.id FROM "+table+" n JOIN "+table+" src ON n.project_id=src.project_id AND "+siblings+" WHERE src.project_id=? AND src.id=? ORDER BY n.tree_position IS NULL,n.tree_position,"+fallback, s.projectID, in.ID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			return false, err
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		return false, err
	}
	from, to := slices.Index(ids, in.ID), slices.Index(ids, in.TargetID)
	if from < 0 || to < 0 {
		return false, invalid
	}
	if from < to {
		to--
	}
	if in.Position == "after" {
		to++
	}
	if from == to {
		return true, nil
	}
	ids = slices.Insert(slices.Delete(ids, from, from+1), to, in.ID)
	stmt, err := tx.Prepare("UPDATE " + table + " SET tree_position=? WHERE project_id=? AND id=?")
	if err != nil {
		return false, err
	}
	defer stmt.Close()
	for i, id := range ids {
		if _, err = stmt.Exec(i, s.projectID, id); err != nil {
			return false, err
		}
	}
	return true, tx.Commit()
}

package storage

import (
	"context"
	"database/sql"
	"time"
)

type RecoveryResult struct {
	ProjectID           string  `json:"projectId"`
	KnowledgeViewID     *string `json:"knowledgeViewId"`
	RemovedStagingViews int64   `json:"removedStagingViews"`
	RecoveryState       string  `json:"recoveryState"`
}

// Recover deletes only inactive staging generations. Retired and active views are retained.
func Recover(projectID, root string) (RecoveryResult, error) {
	lock, err := lockProject(root)
	if err != nil {
		return RecoveryResult{}, err
	}
	defer unlockProject(lock)
	info, err := initUnlocked(projectID, root)
	if err != nil {
		return RecoveryResult{}, err
	}
	db, err := open(info.Path, "rwc")
	if err != nil {
		return RecoveryResult{}, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return RecoveryResult{}, err
	}
	defer tx.Rollback()
	if err := ensureKnowledge(ctx, tx); err != nil {
		return RecoveryResult{}, err
	}
	predicate := "view_id IN (SELECT id FROM knowledge_views WHERE state='staging' AND id NOT IN (SELECT view_id FROM active_knowledge_view))"
	for _, table := range []string{"resolutions", "curated_claims", "view_metadata", "knowledge_view_repositories"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE "+predicate); err != nil {
			return RecoveryResult{}, err
		}
	}
	result, err := tx.ExecContext(ctx, "DELETE FROM knowledge_views WHERE state='staging' AND id NOT IN (SELECT view_id FROM active_knowledge_view)")
	if err != nil {
		return RecoveryResult{}, err
	}
	removed, _ := result.RowsAffected()
	var active sql.NullString
	err = tx.QueryRowContext(ctx, "SELECT view_id FROM active_knowledge_view WHERE singleton=1").Scan(&active)
	if err != nil && err != sql.ErrNoRows {
		return RecoveryResult{}, err
	}
	if err := tx.Commit(); err != nil {
		return RecoveryResult{}, err
	}
	var id *string
	if active.Valid {
		id = &active.String
	}
	return RecoveryResult{projectID, id, removed, "clean"}, nil
}

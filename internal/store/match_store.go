package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task207-sherdrefit/internal/model"
)

// MatchStore 候选拼接边仓储。
type MatchStore struct {
	db *DB
}

// NewMatchStore 构造候选边仓储。
func NewMatchStore(db *DB) *MatchStore { return &MatchStore{db: db} }

// ReplaceBatch 以事务清空并重建批次下全部候选边。
func (s *MatchStore) ReplaceBatch(batchID string, edges []model.CandidateEdge) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`DELETE FROM candidate_edges WHERE batch_id = ?`, batchID); err != nil {
		return fmt.Errorf("clear edges: %w", err)
	}
	for i := range edges {
		edges[i].ID = newID()
		edges[i].BatchID = batchID
		edges[i].ComputedAt = time.Now().UTC()
		if _, err := tx.Exec(
			`INSERT INTO candidate_edges (id, batch_id, sherd_a, sherd_b, edge_compat, glaze_continuity, break_match, score, computed_at)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			edges[i].ID, edges[i].BatchID, edges[i].SherdA, edges[i].SherdB,
			edges[i].EdgeCompat, edges[i].GlazeContinuity, edges[i].BreakMatch, edges[i].Score,
			edges[i].ComputedAt.Format(time.RFC3339Nano),
		); err != nil {
			return fmt.Errorf("insert edge: %w", err)
		}
	}
	return tx.Commit()
}

// ListByBatch 列出批次候选边（按得分倒序）。
func (s *MatchStore) ListByBatch(batchID string) ([]model.CandidateEdge, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, sherd_a, sherd_b, edge_compat, glaze_continuity, break_match, score, computed_at
		 FROM candidate_edges WHERE batch_id = ? ORDER BY score DESC`, batchID)
	if err != nil {
		return nil, fmt.Errorf("list edges: %w", err)
	}
	defer rows.Close()
	var out []model.CandidateEdge
	for rows.Next() {
		var e model.CandidateEdge
		var computed string
		if err := rows.Scan(&e.ID, &e.BatchID, &e.SherdA, &e.SherdB, &e.EdgeCompat, &e.GlazeContinuity, &e.BreakMatch, &e.Score, &computed); err != nil {
			return nil, fmt.Errorf("scan edge: %w", err)
		}
		e.ComputedAt = parseRFC(computed)
		out = append(out, e)
	}
	return out, rows.Err()
}

// Get 按 ID 读取候选边。
func (s *MatchStore) Get(id string) (*model.CandidateEdge, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, sherd_a, sherd_b, edge_compat, glaze_continuity, break_match, score, computed_at
		 FROM candidate_edges WHERE id = ?`, id)
	var e model.CandidateEdge
	var computed string
	if err := row.Scan(&e.ID, &e.BatchID, &e.SherdA, &e.SherdB, &e.EdgeCompat, &e.GlazeContinuity, &e.BreakMatch, &e.Score, &computed); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("get edge: %w", err)
	}
	e.ComputedAt = parseRFC(computed)
	return &e, nil
}

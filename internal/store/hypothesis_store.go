package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task207-sherdrefit/internal/model"
)

// HypothesisStore 拼接假设仓储。
type HypothesisStore struct {
	db *DB
}

// NewHypothesisStore 构造假设仓储。
func NewHypothesisStore(db *DB) *HypothesisStore { return &HypothesisStore{db: db} }

// Create 插入假设及其成员（事务）。
func (s *HypothesisStore) Create(h *model.Hypothesis) error {
	h.ID = newID()
	h.Version = 1
	h.CreatedAt = time.Now().UTC()
	h.UpdatedAt = h.CreatedAt
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(
		`INSERT INTO hypotheses (id, batch_id, name, status, version, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		h.ID, h.BatchID, h.Name, string(h.Status), h.Version,
		h.CreatedAt.Format(time.RFC3339Nano), h.UpdatedAt.Format(time.RFC3339Nano),
	); err != nil {
		return fmt.Errorf("insert hypothesis: %w", err)
	}
	if err := insertMembers(tx, h.ID, h.Members); err != nil {
		return err
	}
	return tx.Commit()
}

// Get 按 ID 读取假设（含成员）。
func (s *HypothesisStore) Get(id string) (*model.Hypothesis, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, name, status, version, created_at, updated_at FROM hypotheses WHERE id = ?`, id)
	h, err := s.scan(row)
	if err != nil {
		if errors.Is(err, model.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	members, err := s.members(id)
	if err != nil {
		return nil, err
	}
	h.Members = members
	return h, nil
}

// ListByBatch 列出批次假设。
func (s *HypothesisStore) ListByBatch(batchID string) ([]*model.Hypothesis, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, name, status, version, created_at, updated_at
		 FROM hypotheses WHERE batch_id = ? ORDER BY created_at ASC`, batchID)
	if err != nil {
		return nil, fmt.Errorf("list hypotheses: %w", err)
	}
	var out []*model.Hypothesis
	for rows.Next() {
		h, err := s.scan(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, h)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// 关闭 rows 后再逐条加载成员，避免单连接池下嵌套查询死锁。
	for _, h := range out {
		members, err := s.members(h.ID)
		if err != nil {
			return nil, err
		}
		h.Members = members
	}
	return out, nil
}

// Transition 以乐观锁更新假设状态。
func (s *HypothesisStore) Transition(id string, status model.HypothesisStatus, expected int) (*model.Hypothesis, error) {
	res, err := s.db.Exec(
		`UPDATE hypotheses SET status = ?, version = version + 1, updated_at = ? WHERE id = ? AND version = ?`,
		string(status), nowRFC(), id, expected,
	)
	if err != nil {
		return nil, fmt.Errorf("transition hypothesis: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if _, getErr := s.Get(id); getErr != nil {
			return nil, getErr
		}
		return nil, model.ErrConflict
	}
	return s.Get(id)
}

// AddMembers 追加成员陶片（乐观锁，事务）。
func (s *HypothesisStore) AddMembers(id string, memberIDs []string, expected int) (*model.Hypothesis, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(
		`UPDATE hypotheses SET version = version + 1, updated_at = ? WHERE id = ? AND version = ?`,
		nowRFC(), id, expected,
	)
	if err != nil {
		return nil, fmt.Errorf("bump hypothesis version: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if _, getErr := s.Get(id); getErr != nil {
			return nil, getErr
		}
		return nil, model.ErrConflict
	}
	// 取当前成员最大 ord 续接。
	var maxOrd int
	if err := tx.QueryRow(`SELECT COALESCE(MAX(ord), -1) FROM hypothesis_members WHERE hypothesis_id = ?`, id).Scan(&maxOrd); err != nil {
		return nil, fmt.Errorf("max ord: %w", err)
	}
	for i, m := range memberIDs {
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO hypothesis_members (hypothesis_id, sherd_id, ord) VALUES (?, ?, ?)`,
			id, m, maxOrd+i+1,
		); err != nil {
			return nil, fmt.Errorf("insert member: %w", err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(id)
}

// members 读取假设成员（按 ord 排序）。
func (s *HypothesisStore) members(id string) ([]string, error) {
	rows, err := s.db.Query(
		`SELECT sherd_id FROM hypothesis_members WHERE hypothesis_id = ? ORDER BY ord ASC`, id)
	if err != nil {
		return nil, fmt.Errorf("query members: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var sid string
		if err := rows.Scan(&sid); err != nil {
			return nil, fmt.Errorf("scan member: %w", err)
		}
		out = append(out, sid)
	}
	return out, rows.Err()
}

// scan 扫描假设基础字段。
func (s *HypothesisStore) scan(row scanner) (*model.Hypothesis, error) {
	var h model.Hypothesis
	var created, updated string
	if err := row.Scan(&h.ID, &h.BatchID, &h.Name, &h.Status, &h.Version, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("scan hypothesis: %w", err)
	}
	h.CreatedAt = parseRFC(created)
	h.UpdatedAt = parseRFC(updated)
	return &h, nil
}

// insertMembers 批量插入成员。
func insertMembers(tx *sql.Tx, id string, members []string) error {
	for i, m := range members {
		if _, err := tx.Exec(
			`INSERT INTO hypothesis_members (hypothesis_id, sherd_id, ord) VALUES (?, ?, ?)`,
			id, m, i,
		); err != nil {
			return fmt.Errorf("insert member: %w", err)
		}
	}
	return nil
}

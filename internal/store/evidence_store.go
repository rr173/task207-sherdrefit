package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"task207-sherdrefit/internal/model"
)

// EvidenceStore 证据仓储。
type EvidenceStore struct {
	db *DB
}

// NewEvidenceStore 构造证据仓储。
func NewEvidenceStore(db *DB) *EvidenceStore { return &EvidenceStore{db: db} }

// Add 插入一条证据。
func (s *EvidenceStore) Add(e *model.Evidence) error {
	e.ID = newID()
	e.CreatedAt = time.Now().UTC()
	refs, err := json.Marshal(e.SherdRefs)
	if err != nil {
		return fmt.Errorf("marshal sherd refs: %w", err)
	}
	supports := 0
	if e.Supports {
		supports = 1
	}
	if _, err := s.db.Exec(
		`INSERT INTO evidence (id, hypothesis_id, kind, description, supports, sherd_refs, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ID, e.HypothesisID, e.Kind, e.Description, supports, string(refs),
		e.CreatedAt.Format(time.RFC3339Nano),
	); err != nil {
		return fmt.Errorf("insert evidence: %w", err)
	}
	return nil
}

// ListByHypothesis 列出假设证据（按时间倒序）。
func (s *EvidenceStore) ListByHypothesis(hypID string) ([]model.Evidence, error) {
	rows, err := s.db.Query(
		`SELECT id, hypothesis_id, kind, description, supports, sherd_refs, created_at
		 FROM evidence WHERE hypothesis_id = ? ORDER BY created_at DESC`, hypID)
	if err != nil {
		return nil, fmt.Errorf("list evidence: %w", err)
	}
	defer rows.Close()
	var out []model.Evidence
	for rows.Next() {
		e, err := s.scanEvidence(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *e)
	}
	return out, rows.Err()
}

// CountByHypothesis 统计假设证据条数（支持/否决分列）。
func (s *EvidenceStore) CountByHypothesis(hypID string) (supports, refutes int, err error) {
	rows, err := s.db.Query(`SELECT supports FROM evidence WHERE hypothesis_id = ?`, hypID)
	if err != nil {
		return 0, 0, fmt.Errorf("count evidence: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var sup int
		if err := rows.Scan(&sup); err != nil {
			return 0, 0, err
		}
		if sup == 1 {
			supports++
		} else {
			refutes++
		}
	}
	return supports, refutes, rows.Err()
}

func (s *EvidenceStore) scanEvidence(row scanner) (*model.Evidence, error) {
	var e model.Evidence
	var refsJSON, created string
	var supports int
	if err := row.Scan(&e.ID, &e.HypothesisID, &e.Kind, &e.Description, &supports, &refsJSON, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("scan evidence: %w", err)
	}
	e.Supports = supports == 1
	_ = json.Unmarshal([]byte(refsJSON), &e.SherdRefs)
	e.CreatedAt = parseRFC(created)
	return &e, nil
}

// ConflictStore 冲突仓储。
type ConflictStore struct {
	db *DB
}

// NewConflictStore 构造冲突仓储。
func NewConflictStore(db *DB) *ConflictStore { return &ConflictStore{db: db} }

// Add 插入一条冲突（幂等：同一对假设同类型只存一条，与标记方向无关）。
//
// 冲突是无方向的：(A,B) 与 (B,A) 必须复用同一条记录。CanonicalPair 已在
// 调用方归一化两个 ID 的存储顺序，此处仍以无方向匹配作为兜底——即便调用方
// 传入未归一化的顺序，也不会生成重复冲突。
func (s *ConflictStore) Add(c *model.Conflict) error {
	// 先按归一化存储顺序匹配，命中则复用；否则回退到反向匹配。
	a, b := model.CanonicalPair(c.HypothesisA, c.HypothesisB)
	c.HypothesisA, c.HypothesisB = a, b
	var existingID string
	err := s.db.QueryRow(
		`SELECT id FROM conflicts
		  WHERE kind = ?
		    AND ((hypothesis_a = ? AND hypothesis_b = ?)
		      OR (hypothesis_a = ? AND hypothesis_b = ?))`,
		c.Kind, a, b, b, a,
	).Scan(&existingID)
	if err == nil {
		c.ID = existingID
		return nil // 已存在，幂等返回
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("query conflict: %w", err)
	}
	c.ID = newID()
	c.CreatedAt = time.Now().UTC()
	if _, err := s.db.Exec(
		`INSERT INTO conflicts (id, batch_id, hypothesis_a, hypothesis_b, kind, resolved, resolution, created_at)
		 VALUES (?, ?, ?, ?, ?, 0, '', ?)`,
		c.ID, c.BatchID, c.HypothesisA, c.HypothesisB, c.Kind, c.CreatedAt.Format(time.RFC3339Nano),
	); err != nil {
		return fmt.Errorf("insert conflict: %w", err)
	}
	return nil
}

// Get 按 ID 读取冲突。
func (s *ConflictStore) Get(id string) (*model.Conflict, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, hypothesis_a, hypothesis_b, kind, resolved, resolution, created_at
		 FROM conflicts WHERE id = ?`, id)
	return s.scanConflict(row)
}

// ListByBatch 列出批次冲突。
func (s *ConflictStore) ListByBatch(batchID string) ([]*model.Conflict, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, hypothesis_a, hypothesis_b, kind, resolved, resolution, created_at
		 FROM conflicts WHERE batch_id = ? ORDER BY created_at ASC`, batchID)
	if err != nil {
		return nil, fmt.Errorf("list conflicts: %w", err)
	}
	defer rows.Close()
	var out []*model.Conflict
	for rows.Next() {
		c, err := s.scanConflict(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// ListOpenByHypothesis 列出与某假设相关的未解决冲突。
func (s *ConflictStore) ListOpenByHypothesis(hypID string) ([]*model.Conflict, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, hypothesis_a, hypothesis_b, kind, resolved, resolution, created_at
		 FROM conflicts WHERE (hypothesis_a = ? OR hypothesis_b = ?) AND resolved = 0`, hypID, hypID)
	if err != nil {
		return nil, fmt.Errorf("list open conflicts: %w", err)
	}
	defer rows.Close()
	var out []*model.Conflict
	for rows.Next() {
		c, err := s.scanConflict(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// Resolve 标记冲突已解决并记录结论。
func (s *ConflictStore) Resolve(id, resolution string) (*model.Conflict, error) {
	res, err := s.db.Exec(`UPDATE conflicts SET resolved = 1, resolution = ? WHERE id = ?`, resolution, id)
	if err != nil {
		return nil, fmt.Errorf("resolve conflict: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return nil, model.ErrNotFound
	}
	return s.Get(id)
}

func (s *ConflictStore) scanConflict(row scanner) (*model.Conflict, error) {
	var c model.Conflict
	var created string
	var resolved int
	if err := row.Scan(&c.ID, &c.BatchID, &c.HypothesisA, &c.HypothesisB, &c.Kind, &resolved, &c.Resolution, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("scan conflict: %w", err)
	}
	c.Resolved = resolved == 1
	c.CreatedAt = parseRFC(created)
	return &c, nil
}

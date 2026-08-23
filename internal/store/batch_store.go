package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task207-sherdrefit/internal/model"
)

// nowRFC 返回 RFC3339Nano 时间字符串。
func nowRFC() string { return time.Now().UTC().Format(time.RFC3339Nano) }

// parseRFC 解析 RFC3339Nano 时间字符串，失败回退零值。
func parseRFC(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

// BatchStore 发掘批次仓储。
type BatchStore struct {
	db *DB
}

// NewBatchStore 构造批次仓储。
func NewBatchStore(db *DB) *BatchStore { return &BatchStore{db: db} }

// Create 插入新批次。
func (s *BatchStore) Create(b *model.ExcavationBatch) error {
	b.ID = newID()
	b.Version = 1
	b.CreatedAt = time.Now().UTC()
	b.UpdatedAt = b.CreatedAt
	_, err := s.db.Exec(
		`INSERT INTO batches (id, name, site, status, version, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		b.ID, b.Name, b.Site, string(b.Status), b.Version, b.CreatedAt.Format(time.RFC3339Nano), b.UpdatedAt.Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("insert batch: %w", err)
	}
	return nil
}

// Get 按 ID 读取批次。
func (s *BatchStore) Get(id string) (*model.ExcavationBatch, error) {
	row := s.db.QueryRow(
		`SELECT id, name, site, status, version, created_at, updated_at FROM batches WHERE id = ?`, id)
	var b model.ExcavationBatch
	var created, updated string
	if err := row.Scan(&b.ID, &b.Name, &b.Site, &b.Status, &b.Version, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("get batch: %w", err)
	}
	b.CreatedAt = parseRFC(created)
	b.UpdatedAt = parseRFC(updated)
	return &b, nil
}

// List 列出全部批次（按创建时间倒序）。
func (s *BatchStore) List() ([]*model.ExcavationBatch, error) {
	rows, err := s.db.Query(
		`SELECT id, name, site, status, version, created_at, updated_at FROM batches ORDER BY created_at DESC`)
	if err != nil {
		return nil, fmt.Errorf("list batches: %w", err)
	}
	defer rows.Close()
	var out []*model.ExcavationBatch
	for rows.Next() {
		var b model.ExcavationBatch
		var created, updated string
		if err := rows.Scan(&b.ID, &b.Name, &b.Site, &b.Status, &b.Version, &created, &updated); err != nil {
			return nil, fmt.Errorf("scan batch: %w", err)
		}
		b.CreatedAt = parseRFC(created)
		b.UpdatedAt = parseRFC(updated)
		out = append(out, &b)
	}
	return out, rows.Err()
}

// Transition 以乐观锁更新批次状态：仅当当前 version 与 expected 一致才写入。
func (s *BatchStore) Transition(id string, status model.BatchStatus, expected int) (*model.ExcavationBatch, error) {
	current, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if !current.Status.CanTransition(status) {
		return nil, model.ErrInvalidTransition
	}
	res, err := s.db.Exec(
		`UPDATE batches SET status = ?, version = version + 1, updated_at = ? WHERE id = ? AND version = ?`,
		string(status), nowRFC(), id, expected,
	)
	if err != nil {
		return nil, fmt.Errorf("transition batch: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		// 区分「不存在」与「版本冲突」。
		if _, getErr := s.Get(id); getErr != nil {
			return nil, getErr
		}
		return nil, model.ErrConflict
	}
	return s.Get(id)
}

package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"task207-sherdrefit/internal/model"
)

// SherdStore 陶片仓储。
type SherdStore struct {
	db *DB
}

// NewSherdStore 构造陶片仓储。
func NewSherdStore(db *DB) *SherdStore { return &SherdStore{db: db} }

// Create 插入陶片及其断口标记（事务）。photo_hash 全局唯一。
func (s *SherdStore) Create(sh *model.Sherd) error {
	sh.ID = newID()
	sh.Version = 1
	sh.CreatedAt = time.Now().UTC()
	sh.UpdatedAt = sh.CreatedAt
	pts, err := json.Marshal(sh.EdgeProfile.Points)
	if err != nil {
		return fmt.Errorf("marshal edge points: %w", err)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(
		`INSERT OR REPLACE INTO sherds (id, batch_id, label, photo_hash, edge_points, edge_length,
		 glaze_color, glaze_thickness, glaze_texture, status, group_id, version, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sh.ID, sh.BatchID, sh.Label, sh.PhotoHash, string(pts), sh.EdgeProfile.Length,
		sh.GlazeLayer.Color, sh.GlazeLayer.Thickness, sh.GlazeLayer.Texture,
		string(sh.Status), nullableStr(sh.GroupID), sh.Version,
		sh.CreatedAt.Format(time.RFC3339Nano), sh.UpdatedAt.Format(time.RFC3339Nano),
	); err != nil {
		return fmt.Errorf("insert sherd: %w", err)
	}
	if err := insertBreakMarks(tx, sh.ID, sh.BreakMarks); err != nil {
		return err
	}
	return tx.Commit()
}

// Get 按 ID 读取陶片（含断口标记）。
func (s *SherdStore) Get(id string) (*model.Sherd, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, label, photo_hash, edge_points, edge_length,
		 glaze_color, glaze_thickness, glaze_texture, status, group_id, version, created_at, updated_at
		 FROM sherds WHERE id = ?`, id)
	sh, err := s.scanBase(row)
	if err != nil {
		return nil, err
	}
	if err := s.loadMarks(sh); err != nil {
		return nil, err
	}
	return sh, nil
}

// GetByPhotoHash 按照片哈希读取陶片（幂等键）。
func (s *SherdStore) GetByPhotoHash(hash string) (*model.Sherd, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, label, photo_hash, edge_points, edge_length,
		 glaze_color, glaze_thickness, glaze_texture, status, group_id, version, created_at, updated_at
		 FROM sherds WHERE photo_hash = ?`, hash)
	sh, err := s.scanBase(row)
	if err != nil {
		return nil, err
	}
	if err := s.loadMarks(sh); err != nil {
		return nil, err
	}
	return sh, nil
}

// ListByBatch 列出批次下全部陶片。
func (s *SherdStore) ListByBatch(batchID string) ([]*model.Sherd, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, label, photo_hash, edge_points, edge_length,
		 glaze_color, glaze_thickness, glaze_texture, status, group_id, version, created_at, updated_at
		 FROM sherds WHERE batch_id = ? ORDER BY created_at ASC`, batchID)
	if err != nil {
		return nil, fmt.Errorf("list sherds: %w", err)
	}
	var out []*model.Sherd
	for rows.Next() {
		sh, err := s.scanBase(rows)
		if err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, sh)
	}
	if err := rows.Close(); err != nil {
		return nil, err
	}
	// 关闭 rows 后再逐条加载断口标记，避免单连接池下嵌套查询死锁。
	for _, sh := range out {
		if err := s.loadMarks(sh); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Update 以乐观锁更新陶片特征与状态（事务，含断口标记重建）。
func (s *SherdStore) Update(sh *model.Sherd, expected int) (*model.Sherd, error) {
	pts, err := json.Marshal(sh.EdgeProfile.Points)
	if err != nil {
		return nil, fmt.Errorf("marshal edge points: %w", err)
	}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	res, err := tx.Exec(
		`UPDATE sherds SET label = ?, edge_points = ?, edge_length = ?,
		 glaze_color = ?, glaze_thickness = ?, glaze_texture = ?, status = ?,
		 version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ?`,
		sh.Label, string(pts), sh.EdgeProfile.Length,
		sh.GlazeLayer.Color, sh.GlazeLayer.Thickness, sh.GlazeLayer.Texture, string(sh.Status),
		nowRFC(), sh.ID, expected,
	)
	if err != nil {
		return nil, fmt.Errorf("update sherd: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if _, getErr := s.Get(sh.ID); getErr != nil {
			return nil, getErr
		}
		return nil, model.ErrConflict
	}
	if _, err := tx.Exec(`DELETE FROM sherd_break_marks WHERE sherd_id = ?`, sh.ID); err != nil {
		return nil, fmt.Errorf("clear break marks: %w", err)
	}
	if err := insertBreakMarks(tx, sh.ID, sh.BreakMarks); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return s.Get(sh.ID)
}

// SetGroup 把陶片归入确认组（group_id），乐观锁更新。
func (s *SherdStore) SetGroup(id string, groupID *string, expected int) error {
	res, err := s.db.Exec(
		`UPDATE sherds SET group_id = ?, status = ?, version = version + 1, updated_at = ?
		 WHERE id = ? AND version = ?`,
		nullableStr(groupID), groupStatus(groupID), nowRFC(), id, expected,
	)
	if err != nil {
		return fmt.Errorf("set group: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if _, getErr := s.Get(id); getErr != nil {
			return getErr
		}
		return model.ErrConflict
	}
	return nil
}

// SetStatus 更新陶片状态（乐观锁）。
func (s *SherdStore) SetStatus(id string, status model.SherdStatus, expected int) error {
	res, err := s.db.Exec(
		`UPDATE sherds SET status = ?, version = version + 1, updated_at = ? WHERE id = ? AND version = ?`,
		string(status), nowRFC(), id, expected,
	)
	if err != nil {
		return fmt.Errorf("set sherd status: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		if _, getErr := s.Get(id); getErr != nil {
			return getErr
		}
		return model.ErrConflict
	}
	return nil
}

// scanner 抽象 *sql.Row 与 *sql.Rows 共用的 Scan 方法。
type scanner interface {
	Scan(dest ...any) error
}

// scanBase 把一行扫描为 Sherd（不含断口标记）。
func (s *SherdStore) scanBase(row scanner) (*model.Sherd, error) {
	var sh model.Sherd
	var ptsJSON, created, updated string
	var groupID sql.NullString
	if err := row.Scan(&sh.ID, &sh.BatchID, &sh.Label, &sh.PhotoHash, &ptsJSON, &sh.EdgeProfile.Length,
		&sh.GlazeLayer.Color, &sh.GlazeLayer.Thickness, &sh.GlazeLayer.Texture, &sh.Status,
		&groupID, &sh.Version, &created, &updated); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("scan sherd: %w", err)
	}
	if err := json.Unmarshal([]byte(ptsJSON), &sh.EdgeProfile.Points); err != nil {
		return nil, fmt.Errorf("unmarshal edge points: %w", err)
	}
	if groupID.Valid {
		g := groupID.String
		sh.GroupID = &g
	}
	sh.CreatedAt = parseRFC(created)
	sh.UpdatedAt = parseRFC(updated)
	return &sh, nil
}

// loadMarks 加载陶片断口标记并回填。
func (s *SherdStore) loadMarks(sh *model.Sherd) error {
	marks, err := s.breakMarks(sh.ID)
	if err != nil {
		return err
	}
	sh.BreakMarks = marks
	return nil
}

// breakMarks 加载陶片断口标记。
func (s *SherdStore) breakMarks(sherdID string) ([]model.BreakMark, error) {
	rows, err := s.db.Query(
		`SELECT kind, position, width FROM sherd_break_marks WHERE sherd_id = ? ORDER BY position ASC`, sherdID)
	if err != nil {
		return nil, fmt.Errorf("query break marks: %w", err)
	}
	defer rows.Close()
	var out []model.BreakMark
	for rows.Next() {
		var m model.BreakMark
		if err := rows.Scan(&m.Kind, &m.Position, &m.Width); err != nil {
			return nil, fmt.Errorf("scan break mark: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// insertBreakMarks 批量插入断口标记。
func insertBreakMarks(tx *sql.Tx, sherdID string, marks []model.BreakMark) error {
	for _, m := range marks {
		if _, err := tx.Exec(
			`INSERT INTO sherd_break_marks (sherd_id, kind, position, width) VALUES (?, ?, ?, ?)`,
			sherdID, string(m.Kind), m.Position, m.Width,
		); err != nil {
			return fmt.Errorf("insert break mark: %w", err)
		}
	}
	return nil
}

// groupStatus 依据 group_id 推导陶片状态。
func groupStatus(groupID *string) string {
	if groupID != nil {
		return string(model.SherdGrouped)
	}
	return string(model.SherdMatchable)
}

// nullableStr 把 *string 转为可存 NULL 的值。
func nullableStr(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	"task207-sherdrefit/internal/model"
)

// VersionStore 研究版本仓储。
type VersionStore struct {
	db *DB
}

// NewVersionStore 构造版本仓储。
func NewVersionStore(db *DB) *VersionStore { return &VersionStore{db: db} }

// Create 插入新研究版本（version_no 批次内单调递增，事务）。
func (s *VersionStore) Create(v *model.ResearchVersion) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var next int
	if err := tx.QueryRow(
		`SELECT COALESCE(MAX(version_no), 0) + 1 FROM research_versions WHERE batch_id = ?`, v.BatchID,
	).Scan(&next); err != nil {
		return fmt.Errorf("next version no: %w", err)
	}
	v.ID = newID()
	v.VersionNo = next
	v.CreatedAt = time.Now().UTC()
	if _, err := tx.Exec(
		`INSERT INTO research_versions (id, batch_id, status, version_no, snapshot, note, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		v.ID, v.BatchID, string(v.Status), v.VersionNo, string(v.Snapshot), v.Note,
		v.CreatedAt.Format(time.RFC3339Nano),
	); err != nil {
		return fmt.Errorf("insert version: %w", err)
	}
	return tx.Commit()
}

// Get 按 ID 读取研究版本。
func (s *VersionStore) Get(id string) (*model.ResearchVersion, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, status, version_no, snapshot, note, created_at FROM research_versions WHERE id = ?`, id)
	return s.scan(row)
}

// ListByBatch 列出批次版本（版本号倒序）。
func (s *VersionStore) ListByBatch(batchID string) ([]*model.ResearchVersion, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, status, version_no, snapshot, note, created_at
		 FROM research_versions WHERE batch_id = ? ORDER BY version_no DESC`, batchID)
	if err != nil {
		return nil, fmt.Errorf("list versions: %w", err)
	}
	defer rows.Close()
	var out []*model.ResearchVersion
	for rows.Next() {
		v, err := s.scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// SetStatus 更新版本状态。冻结（frozen）版本不可再变更。
func (s *VersionStore) SetStatus(id string, status model.VersionStatus) (*model.ResearchVersion, error) {
	cur, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	if cur.Status == model.VersionFrozen {
		return nil, model.ErrFrozen
	}
	res, err := s.db.Exec(`UPDATE research_versions SET status = ? WHERE id = ?`, string(status), id)
	if err != nil {
		return nil, fmt.Errorf("set version status: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, model.ErrNotFound
	}
	return s.Get(id)
}

// Supersede 把批次内全部冻结版本降级为替代版本（发布新冻结版本前调用）。
func (s *VersionStore) Supersede(batchID string) error {
	_, err := s.db.Exec(
		`UPDATE research_versions SET status = ? WHERE batch_id = ? AND status = ?`,
		string(model.VersionSuperseded), batchID, string(model.VersionFrozen),
	)
	if err != nil {
		return fmt.Errorf("supersede versions: %w", err)
	}
	return nil
}

// Frozen 返回批次当前冻结版本（至多一个）。
func (s *VersionStore) Frozen(batchID string) (*model.ResearchVersion, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, status, version_no, snapshot, note, created_at
		 FROM research_versions WHERE batch_id = ? AND status = ?`, batchID, string(model.VersionFrozen))
	return s.scan(row)
}

func (s *VersionStore) scan(row scanner) (*model.ResearchVersion, error) {
	var v model.ResearchVersion
	var created string
	if err := row.Scan(&v.ID, &v.BatchID, &v.Status, &v.VersionNo, &v.Snapshot, &v.Note, &created); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotFound
		}
		return nil, fmt.Errorf("scan version: %w", err)
	}
	v.CreatedAt = parseRFC(created)
	return &v, nil
}

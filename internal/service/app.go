// Package service 编排领域业务：状态机流转、并发不变量与跨仓储事务。
package service

import (
	"task207-sherdrefit/internal/store"
)

// App 应用装配：持有数据库连接与各领域服务。
type App struct {
	db         *store.DB
	Batches    *BatchService
	Sherds     *SherdService
	Matches    *MatchService
	Hypotheses *HypothesisService
	Versions   *VersionService
}

// NewApp 打开数据库并装配全部服务。
func NewApp(dbPath string) (*App, error) {
	db, err := store.Open(dbPath)
	if err != nil {
		return nil, err
	}
	a := &App{db: db}
	a.Batches = NewBatchService(db)
	a.Sherds = NewSherdService(db)
	a.Matches = NewMatchService(db)
	a.Hypotheses = NewHypothesisService(db)
	a.Versions = NewVersionService(db)
	return a, nil
}

// Close 关闭底层数据库连接。
func (a *App) Close() error { return a.db.Close() }

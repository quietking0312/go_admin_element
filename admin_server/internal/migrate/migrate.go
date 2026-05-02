package migrate

import (
	"admin_server/internal/db"
	"fmt"
	"github.com/jmoiron/sqlx"
	"github.com/quietking0312/component/mtime"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const schemaMigrationsTable = `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(14) PRIMARY KEY,
    applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

// Migration 单个迁移记录
type Migration struct {
	Version     string
	Description string
	UpFile      string
	DownFile    string
}

// Manager 迁移管理器
type Manager struct {
	migrationsDir string
}

// NewManager 创建迁移管理器
func NewManager(migrationsDir string) *Manager {
	return &Manager{migrationsDir: migrationsDir}
}

// Init 初始化迁移表
func (m *Manager) Init() error {
	_, err := db.Exec(schemaMigrationsTable)
	return err
}

// Create 创建新的迁移文件对
func (m *Manager) Create(name string, ext string) error {
	if err := os.MkdirAll(m.migrationsDir, 0755); err != nil {
		return fmt.Errorf("创建迁移目录失败: %w", err)
	}

	timestamp := mtime.NowStr(mtime.TimeLayoutCompactDateTime)
	safeName := strings.ReplaceAll(name, " ", "_")

	upFile := filepath.Join(m.migrationsDir, fmt.Sprintf("%s_%s.up.%s", timestamp, safeName, ext))
	downFile := filepath.Join(m.migrationsDir, fmt.Sprintf("%s_%s.down.%s", timestamp, safeName, ext))

	upTemplate := fmt.Sprintf("-- Migration: %s\n-- Created at: %s\n\n", name, mtime.NowStr(mtime.TimeTemplate1))
	downTemplate := fmt.Sprintf("-- Rollback: %s\n-- Created at: %s\n\n", name, mtime.NowStr(mtime.TimeTemplate1))

	if err := os.WriteFile(upFile, []byte(upTemplate), 0644); err != nil {
		return fmt.Errorf("创建 up 文件失败: %w", err)
	}
	if err := os.WriteFile(downFile, []byte(downTemplate), 0644); err != nil {
		return fmt.Errorf("创建 down 文件失败: %w", err)
	}

	fmt.Printf("创建迁移文件:\n  %s\n  %s\n", upFile, downFile)
	return nil
}

// Status 返回迁移状态
func (m *Manager) Status() (*StatusResult, error) {
	if err := m.Init(); err != nil {
		return nil, err
	}

	migrations, err := m.loadMigrations()
	if err != nil {
		return nil, err
	}

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return nil, err
	}

	result := &StatusResult{
		Applied:   []Migration{},
		Pending:   []Migration{},
		All:       migrations,
		AppliedAt: applied,
	}

	for _, mig := range migrations {
		if _, ok := applied[mig.Version]; ok {
			result.Applied = append(result.Applied, mig)
		} else {
			result.Pending = append(result.Pending, mig)
		}
	}

	return result, nil
}

// Up 执行升级迁移
func (m *Manager) Up(step int) error {
	if err := m.Init(); err != nil {
		return err
	}

	migrations, err := m.loadMigrations()
	if err != nil {
		return err
	}

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return err
	}

	executed := 0
	for _, mig := range migrations {
		if _, ok := applied[mig.Version]; ok {
			continue
		}

		if step > 0 && executed >= step {
			break
		}

		if err := m.runMigration(mig, "up"); err != nil {
			return fmt.Errorf("迁移 %s 执行失败: %w", mig.Version, err)
		}

		fmt.Printf("[UP]   已执行: %s %s\n", mig.Version, mig.Description)
		executed++
	}

	if executed == 0 {
		fmt.Println("没有待执行的迁移")
	} else {
		fmt.Printf("成功执行 %d 个迁移\n", executed)
	}

	return nil
}

// PreviewDown 返回即将回滚的迁移列表（不执行）
func (m *Manager) PreviewDown(step int) ([]Migration, error) {
	if err := m.Init(); err != nil {
		return nil, err
	}

	migrations, err := m.loadMigrations()
	if err != nil {
		return nil, err
	}

	applied, err := m.getAppliedMigrations()
	if err != nil {
		return nil, err
	}

	var toRollback []Migration
	for i := len(migrations) - 1; i >= 0; i-- {
		if _, ok := applied[migrations[i].Version]; ok {
			toRollback = append(toRollback, migrations[i])
			if len(toRollback) >= step {
				break
			}
		}
	}

	return toRollback, nil
}

// Down 执行回滚迁移
func (m *Manager) Down(step int) error {
	toRollback, err := m.PreviewDown(step)
	if err != nil {
		return err
	}

	for _, mig := range toRollback {
		if err := m.runMigration(mig, "down"); err != nil {
			return fmt.Errorf("回滚 %s 执行失败: %w", mig.Version, err)
		}
		fmt.Printf("[DOWN] 已回滚: %s %s\n", mig.Version, mig.Description)
	}

	fmt.Printf("成功回滚 %d 个迁移\n", len(toRollback))
	return nil
}

// loadMigrations 加载所有迁移文件
func (m *Manager) loadMigrations() ([]Migration, error) {
	if err := os.MkdirAll(m.migrationsDir, 0755); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(m.migrationsDir)
	if err != nil {
		return nil, err
	}

	// 解析文件名: YYYYMMDDHHMMSS_description.up.sql
	pattern := regexp.MustCompile(`^(\d{14})_(.+)\.(up|down)\.(sql)$`)

	migrations := make(map[string]*Migration)
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		matches := pattern.FindStringSubmatch(entry.Name())
		if matches == nil {
			continue
		}

		version := matches[1]
		desc := matches[2]
		direction := matches[3]

		if migrations[version] == nil {
			migrations[version] = &Migration{
				Version:     version,
				Description: desc,
			}
		}

		filePath := filepath.Join(m.migrationsDir, entry.Name())
		if direction == "up" {
			migrations[version].UpFile = filePath
		} else {
			migrations[version].DownFile = filePath
		}
	}

	// 按版本排序
	var versions []string
	for v := range migrations {
		versions = append(versions, v)
	}
	sort.Strings(versions)

	var result []Migration
	for _, v := range versions {
		result = append(result, *migrations[v])
	}

	return result, nil
}

// getAppliedMigrations 获取已应用的迁移版本
func (m *Manager) getAppliedMigrations() (map[string]time.Time, error) {
	query := `SELECT version, applied_at FROM schema_migrations ORDER BY version`
	rows, err := db.Queryx(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make(map[string]time.Time)
	for rows.Next() {
		var version string
		var appliedAt time.Time
		if err := rows.Scan(&version, &appliedAt); err != nil {
			return nil, err
		}
		result[version] = appliedAt
	}

	return result, rows.Err()
}

// StatusResult 迁移状态结果
type StatusResult struct {
	Applied   []Migration
	Pending   []Migration
	All       []Migration
	AppliedAt map[string]time.Time
}

// runMigration 执行单个迁移（在事务中保证原子性）
func (m *Manager) runMigration(mig Migration, direction string) error {
	var filePath string
	if direction == "up" {
		filePath = mig.UpFile
	} else {
		filePath = mig.DownFile
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("读取文件失败 %s: %w", filePath, err)
	}

	sql := string(content)
	if strings.TrimSpace(sql) == "" {
		return fmt.Errorf("迁移文件为空: %s", filePath)
	}

	return db.WithTransaction(func(tx *sqlx.Tx) error {
		// 执行 SQL
		if _, err := tx.Exec(sql); err != nil {
			return fmt.Errorf("执行 SQL 失败: %w", err)
		}

		// 记录/删除迁移状态
		if direction == "up" {
			_, err = tx.Exec(`INSERT INTO schema_migrations (version) VALUES (?)`, mig.Version)
		} else {
			_, err = tx.Exec(`DELETE FROM schema_migrations WHERE version = ?`, mig.Version)
		}

		return err
	})
}

// LatestVersion 返回最后一个迁移版本号（用于初始化默认数据）
func (m *Manager) LatestVersion() (int64, error) {
	migrations, err := m.loadMigrations()
	if err != nil || len(migrations) == 0 {
		return 0, err
	}
	return strconv.ParseInt(migrations[len(migrations)-1].Version, 10, 64)
}

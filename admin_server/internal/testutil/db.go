package testutil

import (
	"database/sql/driver"
	"fmt"
	"time"

	"admin_server/internal/db"

	"github.com/jmoiron/sqlx"
	"modernc.org/sqlite"
)

func init() {
	// 为 SQLite 注册 NOW() 函数，使其兼容现有 MySQL 代码
	sqlite.MustRegisterDeterministicScalarFunction(
		"NOW",
		0,
		func(ctx *sqlite.FunctionContext, args []driver.Value) (driver.Value, error) {
			return time.Now().Format(time.RFC3339), nil
		},
	)
}

// SetupTestDB 初始化 SQLite 内存数据库作为测试数据库，并创建表结构
func SetupTestDB() error {
	testDB, err := sqlx.Open("sqlite", ":memory:")
	if err != nil {
		return fmt.Errorf("open sqlite failed: %w", err)
	}
	if err := testDB.Ping(); err != nil {
		return fmt.Errorf("ping sqlite failed: %w", err)
	}

	// 替换全局 DB
	db.DB = testDB

	// 创建表结构
	return createTables(testDB)
}

// TeardownTestDB 关闭测试数据库
func TeardownTestDB() error {
	if db.DB != nil {
		return db.DB.Close()
	}
	return nil
}

func createTables(db *sqlx.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS user (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    nickname TEXT,
    email TEXT,
    phone TEXT,
    avatar TEXT,
    role_id INTEGER,
    status INTEGER DEFAULT 1,
    last_login_time DATETIME,
    last_login_ip TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS role (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    role_name TEXT NOT NULL,
    role_code TEXT NOT NULL UNIQUE,
    description TEXT,
    status INTEGER DEFAULT 1,
    sort_order INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS menu (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    parent_id INTEGER DEFAULT 0,
    menu_name TEXT NOT NULL,
    menu_code TEXT,
    path TEXT,
    component TEXT,
    icon TEXT,
    menu_type INTEGER NOT NULL,
    permission TEXT,
    sort_order INTEGER DEFAULT 0,
    status INTEGER DEFAULT 1,
    is_hidden INTEGER DEFAULT 0,
    is_external INTEGER DEFAULT 0,
    external_link TEXT,
    keep_alive INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    deleted_at DATETIME
);

CREATE TABLE IF NOT EXISTS role_menu (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    role_id INTEGER NOT NULL,
    menu_id INTEGER NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`
	_, err := db.Exec(schema)
	return err
}

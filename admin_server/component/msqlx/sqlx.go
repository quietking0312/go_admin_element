package msqlx

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"go.uber.org/zap"
)

var (
	// 全局 DB 实例
	DB *sqlx.DB
)

// Config 数据库配置
type Config struct {
	// 数据库类型 (mysql, postgres, sqlite)
	Driver string
	// 主机地址
	Host string
	// 端口
	Port int
	// 数据库名
	Database string
	// 用户名
	Username string
	// 密码
	Password string
	// 连接字符集
	Charset string
	// 最大连接数
	MaxOpenConns int
	// 最大空闲连接数
	MaxIdleConns int
	// 连接最大存活时间(秒)
	ConnMaxLifetime int
	// 连接最大空闲时间(秒)
	ConnMaxIdleTime int
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Driver:          "mysql",
		Host:            "localhost",
		Port:            3306,
		Database:        "admin",
		Username:        "root",
		Password:        "",
		Charset:         "utf8mb4",
		MaxOpenConns:    100,
		MaxIdleConns:    10,
		ConnMaxLifetime: 3600,
		ConnMaxIdleTime: 300,
	}
}

// Init 初始化数据库连接
func Init(cfg *Config) error {
	if cfg == nil {
		cfg = DefaultConfig()
	}

	// 构建 DSN
	dsn := buildDSN(cfg)

	// 打开数据库连接
	db, err := sqlx.Open(cfg.Driver, dsn)
	if err != nil {
		return fmt.Errorf("open database failed: %w", err)
	}

	// 设置连接池参数
	if cfg.MaxOpenConns > 0 {
		db.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		db.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)
	}
	if cfg.ConnMaxIdleTime > 0 {
		db.SetConnMaxIdleTime(time.Duration(cfg.ConnMaxIdleTime) * time.Second)
	}

	// 验证连接
	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping database failed: %w", err)
	}

	DB = db
	return nil
}

// buildDSN 构建 MySQL DSN
func buildDSN(cfg *Config) string {
	if cfg.Driver == "mysql" {
		// 使用 utf8mb4 字符集并设置 collation，确保能正确处理 Emoji 和特殊字符
		return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&collation=%s_unicode_ci&parseTime=True&loc=Local",
			cfg.Username,
			cfg.Password,
			cfg.Host,
			cfg.Port,
			cfg.Database,
			cfg.Charset,
			cfg.Charset,
		)
	}
	return ""
}

// Close 关闭数据库连接
func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

// Ping 检查数据库连接
func Ping() error {
	if DB != nil {
		return DB.Ping()
	}
	return fmt.Errorf("database not initialized")
}

// ========== 查询方法 ==========

// Get 查询单条记录
func Get(dest interface{}, query string, args ...interface{}) error {
	return DB.Get(dest, query, args...)
}

// GetContext 带上下文的查询单条记录
func GetContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	return DB.GetContext(ctx, dest, query, args...)
}

// Select 查询多条记录
func Select(dest interface{}, query string, args ...interface{}) error {
	return DB.Select(dest, query, args...)
}

// SelectContext 带上下文的查询多条记录
func SelectContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	return DB.SelectContext(ctx, dest, query, args...)
}

// Queryx 查询并返回 sqlx.Rows
func Queryx(query string, args ...interface{}) (*sqlx.Rows, error) {
	return DB.Queryx(query, args...)
}

// QueryxContext 带上下文的查询并返回 sqlx.Rows
func QueryxContext(ctx context.Context, query string, args ...interface{}) (*sqlx.Rows, error) {
	return DB.QueryxContext(ctx, query, args...)
}

// QueryRowx 查询单行并返回 sqlx.Row
func QueryRowx(query string, args ...interface{}) *sqlx.Row {
	return DB.QueryRowx(query, args...)
}

// QueryRowxContext 带上下文的查询单行并返回 sqlx.Row
func QueryRowxContext(ctx context.Context, query string, args ...interface{}) *sqlx.Row {
	return DB.QueryRowxContext(ctx, query, args...)
}

// ========== 执行方法 ==========

// Exec 执行 SQL 语句
func Exec(query string, args ...interface{}) (sql.Result, error) {
	return DB.Exec(query, args...)
}

// ExecContext 带上下文的执行 SQL 语句
func ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return DB.ExecContext(ctx, query, args...)
}

// MustExec 执行 SQL 语句，出错时 panic
func MustExec(query string, args ...interface{}) sql.Result {
	return DB.MustExec(query, args...)
}

// MustExecContext 带上下文的执行 SQL 语句，出错时 panic
func MustExecContext(ctx context.Context, query string, args ...interface{}) sql.Result {
	return DB.MustExecContext(ctx, query, args...)
}

// ========== 事务方法 ==========

// Begin 开始事务
func Begin() (*sqlx.Tx, error) {
	return DB.Beginx()
}

// BeginContext 带上下文的开始事务
func BeginContext(ctx context.Context) (*sqlx.Tx, error) {
	return DB.BeginTxx(ctx, nil)
}

// WithTransaction 使用函数执行事务
func WithTransaction(fn func(tx *sqlx.Tx) error) error {
	tx, err := Begin()
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// WithTransactionContext 带上下文的使用函数执行事务
func WithTransactionContext(ctx context.Context, fn func(tx *sqlx.Tx) error) error {
	tx, err := BeginContext(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit()
}

// ========== 便捷方法 ==========

// NamedQuery 命名查询
func NamedQuery(query string, arg interface{}) (*sqlx.Rows, error) {
	return DB.NamedQuery(query, arg)
}

// NamedQueryContext 带上下文的命名查询
func NamedQueryContext(ctx context.Context, query string, arg interface{}) (*sqlx.Rows, error) {
	return DB.NamedQueryContext(ctx, query, arg)
}

// NamedExec 命名执行
func NamedExec(query string, arg interface{}) (sql.Result, error) {
	return DB.NamedExec(query, arg)
}

// NamedExecContext 带上下文的命名执行
func NamedExecContext(ctx context.Context, query string, arg interface{}) (sql.Result, error) {
	return DB.NamedExecContext(ctx, query, arg)
}

// Prepare 预编译语句
func Prepare(query string) (*sqlx.Stmt, error) {
	return DB.Preparex(query)
}

// PrepareContext 带上下文的预编译语句
func PrepareContext(ctx context.Context, query string) (*sqlx.Stmt, error) {
	return DB.PreparexContext(ctx, query)
}

// ========== 高级方法 ==========

// In 处理 IN 查询
// query = "SELECT * FROM user WHERE id IN (?)"
// args = []int{1, 2, 3}
// 返回: "SELECT * FROM user WHERE id IN (?, ?, ?)", []interface{}{1, 2, 3}
func In(query string, args ...interface{}) (string, []interface{}, error) {
	return sqlx.In(query, args...)
}

// Rebind 重新绑定参数
// MySQL: ? -> ?
// PostgreSQL: ? -> $1, $2, ...
func Rebind(query string) string {
	return DB.Rebind(query)
}

// DriverName 返回数据库驱动名称
func DriverName() string {
	return DB.DriverName()
}

// Stats 返回数据库统计信息
func Stats() interface{} {
	return DB.Stats()
}

// ========== 日志集成 ==========

// SetLogger 设置 zap logger
func SetLogger(logger *zap.Logger) {
	// sqlx 本身不直接支持设置 logger
	// 这里可以配合 github.com/luna-duclos/instrumentedsql 实现 SQL 日志记录
}

// ========== 模型扫描 ==========

// ScanStruct 扫描单条记录到结构体
func ScanStruct(rows *sqlx.Rows, dest interface{}) error {
	return rows.StructScan(dest)
}

// ScanMap 扫描单条记录到 map
func ScanMap(rows *sqlx.Rows, dest map[string]interface{}) error {
	return rows.MapScan(dest)
}

// ScanSlice 扫描单条记录到 slice
func ScanSlice(rows *sqlx.Rows) ([]interface{}, error) {
	return rows.SliceScan()
}

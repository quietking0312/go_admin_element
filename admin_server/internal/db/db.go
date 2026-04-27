package db

import (
	"context"
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/quietking0312/component/msql"
)

var (
	db *msql.SqlxDB
	// DB 暴露底层 sqlx.DB 实例（测试时可替换）
	DB *sqlx.DB
)

// Init 初始化数据库连接
func Init(driverName, dataSourceName string, opts ...msql.Option) error {
	var err error
	db, err = msql.NewSqlxDB(append([]msql.Option{
		msql.DriverName(driverName),
		msql.DataSourceName(dataSourceName),
	}, opts...)...)
	if err != nil {
		return err
	}
	DB = db.DB
	return nil
}

// Close 关闭数据库连接
func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

// Get 查询单条记录
func Get(dest interface{}, query string, args ...interface{}) error {
	return db.Get(dest, query, args...)
}

// Select 查询多条记录
func Select(dest interface{}, query string, args ...interface{}) error {
	return db.Select(dest, query, args...)
}

// Exec 执行 SQL
func Exec(query string, args ...interface{}) (sql.Result, error) {
	return db.Exec(query, args...)
}

// NamedExec 执行命名参数 SQL
func NamedExec(query string, arg interface{}) (sql.Result, error) {
	return db.NamedExec(query, arg)
}

// Queryx 执行查询并返回 Rows（通过底层 sqlx.DB）
func Queryx(query string, args ...interface{}) (*sqlx.Rows, error) {
	return DB.Queryx(query, args...)
}

// GetContext 带上下文的单条查询
func GetContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	return DB.GetContext(ctx, dest, query, args...)
}

// SelectContext 带上下文的多条查询
func SelectContext(ctx context.Context, dest interface{}, query string, args ...interface{}) error {
	return DB.SelectContext(ctx, dest, query, args...)
}

// In 展开切片参数
func In(query string, args ...interface{}) (string, []interface{}, error) {
	return db.In(query, args...)
}

// WithTransaction 在事务中执行回调
func WithTransaction(fn func(tx *sqlx.Tx) error) error {
	return db.BeginTx(nil, func(tx *sqlx.Tx, ctx context.Context) error {
		return fn(tx)
	})
}

// BuildMySQLDSN 根据配置构建 MySQL DSN
func BuildMySQLDSN(host string, port int, database, username, password, charset string) string {
	return fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=%s&parseTime=true&loc=Local",
		username, password, host, port, database, charset)
}

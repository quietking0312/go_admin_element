package migrate

import (
	"os"
	"path/filepath"
	"testing"

	"admin_server/internal/testutil"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	if err := testutil.SetupTestDB(); err != nil {
		panic(err)
	}
	code := m.Run()
	_ = testutil.TeardownTestDB()
	os.Exit(code)
}

func TestManager_Create(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(dir)

	err := m.Create("add_users_table", "sql")
	require.NoError(t, err)

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 2)
}

func TestManager_UpAndDown(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(dir)

	// 创建测试迁移文件
	version := "20250403000001"
	upFile := filepath.Join(dir, version+"_test_create_table.up.sql")
	downFile := filepath.Join(dir, version+"_test_create_table.down.sql")

	err := os.WriteFile(upFile, []byte("CREATE TABLE IF NOT EXISTS test_table (id INTEGER PRIMARY KEY, name TEXT);"), 0644)
	require.NoError(t, err)
	err = os.WriteFile(downFile, []byte("DROP TABLE IF EXISTS test_table;"), 0644)
	require.NoError(t, err)

	// 执行 up
	err = m.Up(0)
	require.NoError(t, err)

	status, err := m.Status()
	require.NoError(t, err)
	assert.Len(t, status.Applied, 1)
	assert.Len(t, status.Pending, 0)

	// 再次执行 up（应该没有新迁移）
	err = m.Up(0)
	require.NoError(t, err)

	// 执行 down
	err = m.Down(1)
	require.NoError(t, err)

	status, err = m.Status()
	require.NoError(t, err)
	assert.Len(t, status.Applied, 0)
	assert.Len(t, status.Pending, 1)
}

func TestManager_Status(t *testing.T) {
	dir := t.TempDir()
	m := NewManager(dir)

	status, err := m.Status()
	require.NoError(t, err)
	assert.Len(t, status.Applied, 0)
	assert.Len(t, status.Pending, 0)
}

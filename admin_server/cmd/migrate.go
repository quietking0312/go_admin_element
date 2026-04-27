package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"admin_server/internal/conf"
	"admin_server/internal/db"
	"admin_server/internal/migrate"

	"github.com/quietking0312/component/msql"
	"github.com/spf13/cobra"
)

var migrationsDir string

// migrateCmd 代表数据库迁移命令
var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "数据库迁移命令",
	Long:  `执行数据库迁移操作，包括升级和回滚。`,
}

// migrateUpCmd 数据库升级命令
var migrateUpCmd = &cobra.Command{
	Use:   "up",
	Short: "执行数据库升级",
	Long:  `执行所有待执行的数据库迁移文件，升级数据库结构。`,
	Run: func(cmd *cobra.Command, args []string) {
		step, _ := cmd.Flags().GetInt("step")

		if err := initDB(); err != nil {
			fmt.Fprintf(os.Stderr, "初始化数据库失败: %v\n", err)
			os.Exit(1)
		}

		manager := migrate.NewManager(migrationsDir)
		if err := manager.Up(step); err != nil {
			fmt.Fprintf(os.Stderr, "数据库升级失败: %v\n", err)
			os.Exit(1)
		}
	},
}

// migrateDownCmd 数据库回滚命令
var migrateDownCmd = &cobra.Command{
	Use:   "down",
	Short: "执行数据库回滚",
	Long:  `回滚数据库迁移，恢复到之前的版本。`,
	Run: func(cmd *cobra.Command, args []string) {
		step, _ := cmd.Flags().GetInt("step")
		if step <= 0 {
			step = 1
		}

		if err := initDB(); err != nil {
			fmt.Fprintf(os.Stderr, "初始化数据库失败: %v\n", err)
			os.Exit(1)
		}

		manager := migrate.NewManager(migrationsDir)
		if err := manager.Down(step); err != nil {
			fmt.Fprintf(os.Stderr, "数据库回滚失败: %v\n", err)
			os.Exit(1)
		}
	},
}

// migrateStatusCmd 查看迁移状态命令
var migrateStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "查看迁移状态",
	Long:  `显示当前数据库迁移的状态和版本信息。`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := initDB(); err != nil {
			fmt.Fprintf(os.Stderr, "初始化数据库失败: %v\n", err)
			os.Exit(1)
		}

		manager := migrate.NewManager(migrationsDir)
		status, err := manager.Status()
		if err != nil {
			fmt.Fprintf(os.Stderr, "获取迁移状态失败: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("数据库迁移状态:")
		fmt.Println("===============")
		fmt.Printf("总迁移数: %d\n", len(status.All))
		fmt.Printf("已应用:   %d\n", len(status.Applied))
		fmt.Printf("待执行:   %d\n", len(status.Pending))
		fmt.Println()

		if len(status.Applied) > 0 {
			fmt.Println("已应用的迁移:")
			for _, m := range status.Applied {
				fmt.Printf("  [✓] %s %s (%s)\n", m.Version, m.Description, status.AppliedAt[m.Version].Format("2006-01-02 15:04:05"))
			}
			fmt.Println()
		}

		if len(status.Pending) > 0 {
			fmt.Println("待执行的迁移:")
			for _, m := range status.Pending {
				fmt.Printf("  [ ] %s %s\n", m.Version, m.Description)
			}
		} else {
			fmt.Println("所有迁移已是最新")
		}
	},
}

// migrateCreateCmd 创建迁移文件命令
var migrateCreateCmd = &cobra.Command{
	Use:   "create [name]",
	Short: "创建新的迁移文件",
	Long:  `创建一个新的数据库迁移文件模板（包含 .up.sql 和 .down.sql）。`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		ext, _ := cmd.Flags().GetString("ext")

		manager := migrate.NewManager(migrationsDir)
		if err := manager.Create(name, ext); err != nil {
			fmt.Fprintf(os.Stderr, "创建迁移文件失败: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	// 默认迁移目录
	exePath, err := os.Getwd()
	if err != nil {
		exePath = "."
	}
	migrationsDir = filepath.Join(exePath, "migrations")

	// 添加子命令
	migrateCmd.AddCommand(migrateUpCmd)
	migrateCmd.AddCommand(migrateDownCmd)
	migrateCmd.AddCommand(migrateStatusCmd)
	migrateCmd.AddCommand(migrateCreateCmd)

	// 添加标志
	migrateUpCmd.Flags().IntP("step", "s", 0, "升级步数，0表示全部")
	migrateDownCmd.Flags().IntP("step", "s", 1, "回滚步数")
	migrateCreateCmd.Flags().StringP("ext", "e", "sql", "迁移文件扩展名")
	migrateCmd.PersistentFlags().StringVar(&migrationsDir, "path", migrationsDir, "迁移文件目录")
}

// initDB 初始化数据库连接（迁移专用）
func initDB() error {
	cfg, err := conf.LoadConfig(cfgFile)
	if err != nil {
		return err
	}
	dsn := db.BuildMySQLDSN(
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Database,
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Charset,
	)

	return db.Init(cfg.Database.Driver, dsn,
		msql.MaxOpenConns(1),
		msql.MaxIdleConns(1),
		msql.ConnMaxLifetime(time.Duration(3600)*time.Second),
		msql.ConnMaxIdleTime(time.Duration(300)*time.Second),
	)
}

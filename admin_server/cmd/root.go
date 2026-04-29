package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// 配置文件路径
	cfgFile string
	// Version 应用版本（编译时通过 -ldflags 注入）
	Version = "dev"
	// BuildTime 构建时间（编译时通过 -ldflags 注入）
	BuildTime = "unknown"
	// GitBranch 构建时的 Git 分支（编译时通过 -ldflags 注入）
	GitBranch = "unknown"
	// GitCommit 构建时的 Git commit hash（编译时通过 -ldflags 注入）
	GitCommit = "unknown"
	// AppName 应用名称
	AppName = "admin-server"
)

// rootCmd 代表根命令
var rootCmd = &cobra.Command{
	Use:   AppName,
	Short: "Admin 管理后台服务端",
	Long: `Admin Server 是一个基于 Go 开发的管理后台服务端应用。
提供用户管理、角色管理、菜单管理等功能。`,
	// 如果有子命令没有指定，则执行这个函数
	Run: func(cmd *cobra.Command, args []string) {
		// 默认执行 server 命令
		serverCmd.Run(cmd, args)
	},
}

// Execute 执行根命令
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// 添加全局标志
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "配置文件路径 (默认: ./server.toml)")

	// 添加子命令
	rootCmd.AddCommand(serverCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(migrateCmd)
}

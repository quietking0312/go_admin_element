package cmd

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"admin_server/internal/conf"
	"admin_server/internal/db"
	"admin_server/internal/router"
	"github.com/gin-gonic/gin"
	"github.com/quietking0312/component/mlog"
	"github.com/quietking0312/component/msql"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// serverCmd 代表启动服务器命令
var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "启动 HTTP 服务器",
	Long:  `启动 Admin Server HTTP 服务，提供 API 接口。`,
	Run:   runServer,
}

func init() {
	// 添加 server 命令特有的标志
	serverCmd.Flags().StringP("host", "H", "", "服务器监听地址")
	serverCmd.Flags().IntP("port", "p", 0, "服务器监听端口")
	serverCmd.Flags().StringP("mode", "m", "", "运行模式 (debug/release/test)")
}

func runServer(cmd *cobra.Command, args []string) {
	// 1. 加载配置
	cfg, err := conf.LoadConfig(cfgFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	// 命令行参数覆盖配置文件
	if host, _ := cmd.Flags().GetString("host"); host != "" {
		cfg.Server.Host = host
	}
	if port, _ := cmd.Flags().GetInt("port"); port != 0 {
		cfg.Server.Port = port
	}
	if mode, _ := cmd.Flags().GetString("mode"); mode != "" {
		cfg.Server.Mode = mode
	}

	// 2. 初始化日志
	logCfg := &mlog.Config{
		Level:      cfg.Log.Level,
		Format:     cfg.Log.Format,
		Output:     cfg.Log.Output,
		Console:    cfg.Log.Console,
		MaxSize:    cfg.Log.MaxSize,
		MaxBackups: cfg.Log.MaxBackups,
		MaxAge:     cfg.Log.MaxAge,
		Compress:   cfg.Log.Compress,
	}
	if err := mlog.Init(logCfg); err != nil {
		fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}
	defer mlog.Sync()

	mlog.Infof("[%s] 服务器启动中...", AppName)
	mlog.Infof("运行模式: %s", cfg.Server.Mode)
	if viper.ConfigFileUsed() != "" {
		mlog.Infof("配置文件: %s", viper.ConfigFileUsed())
	}

	// 3. 初始化数据库
	dsn := db.BuildMySQLDSN(
		cfg.Database.Host,
		cfg.Database.Port,
		cfg.Database.Database,
		cfg.Database.Username,
		cfg.Database.Password,
		cfg.Database.Charset,
	)
	if err := db.Init(cfg.Database.Driver, dsn,
		msql.MaxOpenConns(cfg.Database.MaxOpenConns),
		msql.MaxIdleConns(cfg.Database.MaxIdleConns),
		msql.ConnMaxLifetime(time.Duration(cfg.Database.ConnMaxLifetime)*time.Second),
		msql.ConnMaxIdleTime(time.Duration(cfg.Database.ConnMaxIdleTime)*time.Second),
	); err != nil {
		mlog.Errorf("初始化数据库失败: %v", err)
		os.Exit(1)
	}
	defer db.Close()
	mlog.Info("数据库连接成功")

	// 4. 设置 Gin 模式
	gin.SetMode(cfg.Server.Mode)

	// 5. 初始化路由
	r := router.SetupRouter()

	// 6. 创建 HTTP 服务器
	srv := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler: r,
	}

	// 7. 启动服务器（在 goroutine 中）
	go func() {
		mlog.Infof("服务器监听: %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			mlog.Fatalf("服务器启动失败: %v", err)
		}
	}()

	// 8. 等待中断信号优雅关闭
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	mlog.Info("正在关闭服务器...")

	// 优雅关闭，设置 5 秒超时
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		mlog.Errorf("服务器关闭失败: %v", err)
	}

	mlog.Info("服务器已退出")
}

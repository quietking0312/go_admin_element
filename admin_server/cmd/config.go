package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"admin_server/internal/conf"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// configCmd 代表配置管理命令
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "配置管理命令",
	Long:  `查看、验证、生成配置文件。`,
}

// configShowCmd 显示配置命令
var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "显示当前配置",
	Long:  `加载并显示当前配置文件的配置信息。`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := conf.LoadConfig(cfgFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
			os.Exit(1)
		}

		if viper.ConfigFileUsed() != "" {
			fmt.Printf("配置文件: %s\n", viper.ConfigFileUsed())
		} else if cfgFile != "" {
			fmt.Printf("配置文件: %s (未找到，使用默认配置)\n", cfgFile)
		} else {
			fmt.Println("使用默认配置")
		}

		fmt.Println()
		fmt.Println("=== 服务器配置 ===")
		fmt.Printf("Host: %s\n", cfg.Server.Host)
		fmt.Printf("Port: %d\n", cfg.Server.Port)
		fmt.Printf("Mode: %s\n", cfg.Server.Mode)
		fmt.Printf("ReadTimeout: %d\n", cfg.Server.ReadTimeout)
		fmt.Printf("WriteTimeout: %d\n", cfg.Server.WriteTimeout)

		fmt.Println()
		fmt.Println("=== 数据库配置 ===")
		fmt.Printf("Driver: %s\n", cfg.Database.Driver)
		fmt.Printf("Host: %s\n", cfg.Database.Host)
		fmt.Printf("Port: %d\n", cfg.Database.Port)
		fmt.Printf("Database: %s\n", cfg.Database.Database)
		fmt.Printf("Username: %s\n", cfg.Database.Username)
		fmt.Printf("Charset: %s\n", cfg.Database.Charset)

		fmt.Println()
		fmt.Println("=== 日志配置 ===")
		fmt.Printf("Level: %s\n", cfg.Log.Level)
		fmt.Printf("Format: %s\n", cfg.Log.Format)
		fmt.Printf("Output: %s\n", cfg.Log.Output)
		fmt.Printf("Console: %v\n", cfg.Log.Console)

		fmt.Println()
		fmt.Println("=== JWT配置 ===")
		fmt.Printf("Expire: %d\n", cfg.JWT.Expire)
		fmt.Printf("Issuer: %s\n", cfg.JWT.Issuer)
	},
}

// configInitCmd 初始化配置文件命令
var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "生成默认配置文件",
	Long:  `在指定路径生成默认的配置文件 (TOML 格式)。`,
	Run: func(cmd *cobra.Command, args []string) {
		output, _ := cmd.Flags().GetString("output")
		if output == "" {
			output = "server.toml"
		}

		// 确保目录存在
		dir := filepath.Dir(output)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				fmt.Fprintf(os.Stderr, "创建目录失败: %v\n", err)
				os.Exit(1)
			}
		}

		// 生成默认 TOML 配置
		content := generateDefaultTOMLConfig()

		if err := os.WriteFile(output, []byte(content), 0644); err != nil {
			fmt.Fprintf(os.Stderr, "生成配置文件失败: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("配置文件已生成: %s\n", output)
	},
}

// configCheckCmd 检查配置命令
var configCheckCmd = &cobra.Command{
	Use:   "check",
	Short: "检查配置文件",
	Long:  `验证 TOML 配置文件格式是否正确。`,
	Run: func(cmd *cobra.Command, args []string) {
		v := viper.New()
		v.SetConfigType("toml")

		if cfgFile != "" {
			v.SetConfigFile(cfgFile)
		} else {
			v.SetConfigName("server")
			v.AddConfigPath(".")
			v.AddConfigPath("./config")
		}

		if err := v.ReadInConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "配置文件检查失败: %v\n", err)
			os.Exit(1)
		}

		var cfg conf.Config
		if err := v.Unmarshal(&cfg); err != nil {
			fmt.Fprintf(os.Stderr, "配置文件解析失败: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("配置文件检查通过!")
		fmt.Printf("配置文件路径: %s\n", v.ConfigFileUsed())
		fmt.Printf("服务器地址: %s:%d\n", cfg.Server.Host, cfg.Server.Port)
		fmt.Printf("数据库: %s@%s:%d/%s\n",
			cfg.Database.Username,
			cfg.Database.Host,
			cfg.Database.Port,
			cfg.Database.Database,
		)
	},
}

// generateDefaultTOMLConfig 生成默认 TOML 配置内容
func generateDefaultTOMLConfig() string {
	return `# Admin Server 配置文件
# TOML 格式

# 服务器配置
[server]
host = "0.0.0.0"
port = 8080
mode = "debug"          # debug, release, test
read_timeout = 60
write_timeout = 60
idle_timeout = 120
max_header_bytes = 1    # MB

# 数据库配置
[database]
driver = "mysql"
host = "localhost"
port = 3306
database = "admin"
username = "root"
password = ""
charset = "utf8mb4"
max_open_conns = 100
max_idle_conns = 10
conn_max_lifetime = 3600
conn_max_idle_time = 300

# 日志配置
[log]
level = "info"          # debug, info, warn, error, fatal
format = "console"      # console, json
output = "./logs/app.log"
console = true
max_size = 100          # MB
max_backups = 10
max_age = 30            # days
compress = true

# JWT配置
[jwt]
secret = "your-secret-key-change-in-production"
expire = 86400          # seconds
issuer = "admin-server"
subject = "admin-auth"
`
}

func init() {
	// 添加子命令
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configCheckCmd)

	// 添加 init 命令的标志
	configInitCmd.Flags().StringP("output", "o", "server.toml", "输出文件路径")
}

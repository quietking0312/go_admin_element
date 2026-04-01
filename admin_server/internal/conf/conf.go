package conf

import (
	"fmt"

	"github.com/spf13/viper"
)

// Config 全局配置
type Config struct {
	// 服务器配置
	Server ServerConfig `viper:"server"`
	// 数据库配置
	Database DatabaseConfig `viper:"database"`
	// 日志配置
	Log LogConfig `viper:"log"`
	// JWT配置
	JWT JWTConfig `viper:"jwt"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	// 服务地址
	Host string `viper:"host"`
	// 服务端口
	Port int `viper:"port"`
	// 运行模式: debug, release, test
	Mode string `viper:"mode"`
	// 读取超时时间(秒)
	ReadTimeout int `viper:"read_timeout"`
	// 写入超时时间(秒)
	WriteTimeout int `viper:"write_timeout"`
	// 空闲超时时间(秒)
	IdleTimeout int `viper:"idle_timeout"`
	// 最大请求头大小(MB)
	MaxHeaderBytes int `viper:"max_header_bytes"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	// 数据库驱动: mysql, postgres, sqlite
	Driver string `viper:"driver"`
	// 主机地址
	Host string `viper:"host"`
	// 端口
	Port int `viper:"port"`
	// 数据库名
	Database string `viper:"database"`
	// 用户名
	Username string `viper:"username"`
	// 密码
	Password string `viper:"password"`
	// 连接字符集
	Charset string `viper:"charset"`
	// 最大连接数
	MaxOpenConns int `viper:"max_open_conns"`
	// 最大空闲连接数
	MaxIdleConns int `viper:"max_idle_conns"`
	// 连接最大存活时间(秒)
	ConnMaxLifetime int `viper:"conn_max_lifetime"`
	// 连接最大空闲时间(秒)
	ConnMaxIdleTime int `viper:"conn_max_idle_time"`
}

// LogConfig 日志配置
type LogConfig struct {
	// 日志级别: debug, info, warn, error, fatal
	Level string `viper:"level"`
	// 日志格式: json, console
	Format string `viper:"format"`
	// 日志输出路径
	Output string `viper:"output"`
	// 是否同时输出到控制台
	Console bool `viper:"console"`
	// 日志文件最大大小(MB)
	MaxSize int `viper:"max_size"`
	// 保留旧文件的最大个数
	MaxBackups int `viper:"max_backups"`
	// 保留旧文件的最大天数
	MaxAge int `viper:"max_age"`
	// 是否压缩旧文件
	Compress bool `viper:"compress"`
}

// JWTConfig JWT配置
type JWTConfig struct {
	// JWT密钥
	Secret string `viper:"secret"`
	// Token过期时间(秒)
	Expire int `viper:"expire"`
	// 签发者
	Issuer string `viper:"issuer"`
	// 主题
	Subject string `viper:"subject"`
}

// LoadConfig 从配置文件加载配置
func LoadConfig(configPath string) (*Config, error) {
	v := viper.New()

	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("./config")
		v.AddConfigPath("/etc/admin/")
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config file failed: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config failed: %w", err)
	}

	return &cfg, nil
}

// LoadConfigWithViper 使用已有的 viper 实例加载配置
func LoadConfigWithViper(v *viper.Viper) (*Config, error) {
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config failed: %w", err)
	}
	return &cfg, nil
}

// NewConfig 创建新的配置实例（使用默认值）
func NewConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Host:           "0.0.0.0",
			Port:           8088,
			Mode:           "debug",
			ReadTimeout:    60,
			WriteTimeout:   60,
			IdleTimeout:    120,
			MaxHeaderBytes: 1,
		},
		Database: DatabaseConfig{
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
		},
		Log: LogConfig{
			Level:      "info",
			Format:     "console",
			Output:     "./logs/app.log",
			Console:    true,
			MaxSize:    100,
			MaxBackups: 10,
			MaxAge:     30,
			Compress:   true,
		},
		JWT: JWTConfig{
			Secret:  "your-secret-key",
			Expire:  86400,
			Issuer:  "admin-server",
			Subject: "admin-auth",
		},
	}
}

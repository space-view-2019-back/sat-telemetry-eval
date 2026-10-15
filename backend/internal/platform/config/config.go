package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 应用配置
type Config struct {
	Server             ServerConfig             `yaml:"server"`
	Database           DatabaseConfig           `yaml:"database"`
	Redis              RedisConfig              `yaml:"redis"`
	Log                LogConfig                `yaml:"log"`
	Frontend           FrontendConfig           `yaml:"frontend"`
	Backend            BackendConfig            `yaml:"backend"`
	DingTalk           DingTalkConfig           `yaml:"dingtalk"`
	JWT                JWTConfig                `yaml:"jwt"`
	WebSocket          WebSocketConfig          `yaml:"websocket"`
	SatTelemetryCenter SatTelemetryCenterConfig `yaml:"sat-telemetry-center"`
	ParamSync          ParamSyncConfig          `yaml:"paramsync"`
	JudgeRuleSync      JudgeRuleSyncConfig      `yaml:"judgerulesync"`
	InstructionSync    InstructionSyncConfig    `yaml:"instructionsync"`
	TelemetryPush      TelemetryPushConfig      `yaml:"telemetrypush"`
}

// ServerConfig 服务器配置
type ServerConfig struct {
	Name string `yaml:"name"`
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	PostgreSQL PostgreSQLConfig `yaml:"postgresql"`
	SQLServer  SQLServerConfig  `yaml:"sqlserver"`
	TDengine   TDengineConfig   `yaml:"tdengine"`
}

// TDengineConfig TDengine 过程库配置（历史遥测，默认 REST 6041）
type TDengineConfig struct {
	Enabled         bool   `yaml:"enabled"`
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	Database        string `yaml:"database"`
	Username        string `yaml:"username"`
	Password        string `yaml:"password"`
	Version         string `yaml:"version"` // 如 3.3.2.0；3.x 的 6041 由 taosAdapter 提供
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

// PostgreSQLConfig PostgreSQL配置
type PostgreSQLConfig struct {
	Driver          string `yaml:"driver"`
	Host            string `yaml:"host"`
	Port            int    `yaml:"port"`
	Database        string `yaml:"database"`
	Username        string `yaml:"username"`
	Password        string `yaml:"password"`
	SSLMode         string `yaml:"ssl_mode"`
	Timezone        string `yaml:"timezone"`
	MaxOpenConns    int    `yaml:"max_open_conns"`
	MaxIdleConns    int    `yaml:"max_idle_conns"`
	ConnMaxLifetime int    `yaml:"conn_max_lifetime"`
}

// SQLServerConfig SQL Server配置
type SQLServerConfig struct {
	Enabled         bool                   `yaml:"enabled"`
	Host            string                 `yaml:"host"`
	Port            int                    `yaml:"port"`
	Database        string                 `yaml:"database"`
	Username        string                 `yaml:"username"`
	Password        string                 `yaml:"password"`
	MaxOpenConns    int                    `yaml:"max_open_conns"`
	MaxIdleConns    int                    `yaml:"max_idle_conns"`
	ConnMaxLifetime int                    `yaml:"conn_max_lifetime"`
	Styles          []SQLServerStyleConfig `yaml:"styles"`
}

// SQLServerStyleConfig SQL Server子数据源静态配置（可选，用于覆盖数据库中的配置）
type SQLServerStyleConfig struct {
	StyleCode string `yaml:"style_code"`
	Host      string `yaml:"host"`
	Port      int    `yaml:"port"`
	Database  string `yaml:"database"`
	Username  string `yaml:"username"`
	Password  string `yaml:"password"`
}

// RedisConfig Redis配置
type RedisConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	Password     string `yaml:"password"`
	Database     int    `yaml:"database"`
	PoolSize     int    `yaml:"pool_size"`
	MinIdleConns int    `yaml:"min_idle_conns"`
	DialTimeout  int    `yaml:"dial_timeout"`
	ReadTimeout  int    `yaml:"read_timeout"`
	WriteTimeout int    `yaml:"write_timeout"`
}

// LogConfig 日志配置
type LogConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

// FrontendConfig 前端配置
type FrontendConfig struct {
	URL string `yaml:"url"`
}

// BackendConfig 后端配置
type BackendConfig struct {
	PublicURL string `yaml:"public_url"`
}

// DingTalkConfig 钉钉配置
type DingTalkConfig struct {
	AppKey      string `yaml:"app_key"`
	AppSecret   string `yaml:"app_secret"`
	CorpID      string `yaml:"corp_id"` // 企业ID（用于获取企业内部access_token）
	RedirectURL string `yaml:"redirect_url"`
}

// SatTelemetryCenterConfig 远程平台（sat-telemetry-center）公共接入配置
// paramsync / judgerulesync / instructionsync / telemetrypush 四个推送模块共用这里的请求头，
// 即四者鉴权统一使用同一个 token：sat-telemetry-center.headers.Authorization
type SatTelemetryCenterConfig struct {
	Headers map[string]string `yaml:"headers"` // 公共请求头（Authorization 等）
}

// ParamSyncConfig 参数同步推送配置
// 鉴权使用 sat-telemetry-center.headers.Authorization
type ParamSyncConfig struct {
	Enabled  bool   `yaml:"enabled"`
	BaseURL  string `yaml:"base_url"`  // TODO: 远程服务地址
	CronExpr string `yaml:"cron_expr"` // 定时表达式，默认 "0 */2 * * *"
}

// JudgeRuleSyncConfig 判读规则同步推送配置
// 鉴权使用 sat-telemetry-center.headers.Authorization
type JudgeRuleSyncConfig struct {
	Enabled  bool   `yaml:"enabled"`
	BaseURL  string `yaml:"base_url"`  // 远程服务地址（判读规则发布接口所在服务）
	CronExpr string `yaml:"cron_expr"` // 定时表达式，默认 "0 */2 * * *"（每2小时）
}

// InstructionSyncConfig 卫星指令同步推送配置
// 鉴权使用 sat-telemetry-center.headers.Authorization
type InstructionSyncConfig struct {
	Enabled  bool   `yaml:"enabled"`
	BaseURL  string `yaml:"base_url"`  // 远程服务地址（/api/v1/platform/satellite/instructions/sync 所在服务）
	CronExpr string `yaml:"cron_expr"` // 定时表达式，默认 "0 */2 * * *"（每2小时）
}

// TelemetryPushConfig 遥测数据远程推送配置
// 将 Redis 订阅到的遥测帧/包/参数批量写入远程平台的三个 batch 接口
// 鉴权使用 sat-telemetry-center.headers.Authorization
type TelemetryPushConfig struct {
	Enabled       bool   `yaml:"enabled"`
	BaseURL       string `yaml:"base_url"`       // 远程服务基础地址，默认 http://127.0.0.1:8001
	FramePath     string `yaml:"frame_path"`     // 帧批量写入路径，默认 /api/v1/platform/telemetry/frame/batch
	PackagePath   string `yaml:"package_path"`   // 包批量写入路径，默认 /api/v1/platform/telemetry/package/batch
	ParamPath     string `yaml:"param_path"`     // 参数批量写入路径，默认 /api/v1/platform/telemetry/param/batch
	BatchSize     int    `yaml:"batch_size"`     // 攒批条数阈值，默认 100
	FlushInterval int    `yaml:"flush_interval"` // 攒批间隔（秒），默认 1
	Timeout       int    `yaml:"timeout"`        // 请求超时（秒），默认 10
}

// JWTConfig JWT配置
type JWTConfig struct {
	Secret     string `yaml:"secret"`
	Expiration int    `yaml:"expiration"` // 过期时间（秒）
	Issuer     string `yaml:"issuer"`
}

// WebSocketConfig WebSocket配置
type WebSocketConfig struct {
	Path            string `yaml:"path"`
	ReadBufferSize  int    `yaml:"read_buffer_size"`
	WriteBufferSize int    `yaml:"write_buffer_size"`
	CheckOrigin     bool   `yaml:"check_origin"`
}

var globalConfig *Config

// LoadConfig 加载配置文件
func LoadConfig(configPath string) (*Config, error) {
	// 读取配置文件
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("读取配置文件失败: %v", err)
	}

	// 解析YAML
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %v", err)
	}

	// 环境变量覆盖（优先级：环境变量 > 配置文件）
	overrideByEnv(&cfg)

	// 验证配置
	if err := validateConfig(&cfg); err != nil {
		return nil, err
	}

	globalConfig = &cfg
	return &cfg, nil
}

// GetConfig 获取全局配置
func GetConfig() *Config {
	if globalConfig == nil {
		// 根据APP_ENV环境变量确定配置文件
		configPath := getConfigPath()
		cfg, err := LoadConfig(configPath)
		if err != nil {
			panic(fmt.Sprintf("加载配置失败: %v", err))
		}
		return cfg
	}
	return globalConfig
}

// getConfigPath 获取配置文件路径
func getConfigPath() string {
	// 获取APP_ENV环境变量，默认为空（使用默认配置文件）
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))

	// 确定配置文件名
	configFile := "config.yaml"
	if appEnv != "" {
		configFile = fmt.Sprintf("config.%s.yaml", appEnv)
	}

	// 配置文件路径：backend/configs/config.yaml
	// 获取当前工作目录，然后构造配置文件路径
	workDir, err := os.Getwd()
	if err != nil {
		panic(fmt.Sprintf("获取工作目录失败: %v", err))
	}

	// 如果当前工作目录是backend，则配置文件路径为configs/config.yaml
	// 如果当前工作目录是项目根目录，则配置文件路径为backend/configs/config.yaml
	configPath := filepath.Join(workDir, "configs", configFile)

	fmt.Printf("[配置] APP_ENV=%q, 配置文件=%q, 工作目录=%q\n", appEnv, configPath, workDir)

	// 检查文件是否存在
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// 如果文件不存在，尝试另一种路径
		configPath = filepath.Join(workDir, "backend", "configs", configFile)
		fmt.Printf("[配置] 文件不存在，尝试: %q\n", configPath)
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			// 如果仍然不存在，使用默认配置文件
			configPath = filepath.Join(workDir, "configs", "config.yaml")
			fmt.Printf("[配置] 文件不存在，回退到: %q\n", configPath)
		}
	}

	return configPath
}

// overrideByEnv 使用环境变量覆盖配置
func overrideByEnv(cfg *Config) {
	// 服务器配置
	if port := os.Getenv("SERVER_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Server.Port = p
		}
	}
	if mode := os.Getenv("SERVER_MODE"); mode != "" {
		cfg.Server.Mode = mode
	}

	// 数据库配置
	if host := os.Getenv("DB_HOST"); host != "" {
		cfg.Database.PostgreSQL.Host = host
	}
	if port := os.Getenv("DB_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Database.PostgreSQL.Port = p
		}
	}
	if user := os.Getenv("DB_USER"); user != "" {
		cfg.Database.PostgreSQL.Username = user
	}
	if password := os.Getenv("DB_PASSWORD"); password != "" {
		cfg.Database.PostgreSQL.Password = password
	}
	if dbname := os.Getenv("DB_NAME"); dbname != "" {
		cfg.Database.PostgreSQL.Database = dbname
	}
	if sslmode := os.Getenv("DB_SSLMODE"); sslmode != "" {
		cfg.Database.PostgreSQL.SSLMode = sslmode
	}

	// SQL Server配置
	if enabled := os.Getenv("SQLSERVER_ENABLED"); enabled != "" {
		cfg.Database.SQLServer.Enabled = strings.ToLower(enabled) == "true"
	}
	if host := os.Getenv("SQLSERVER_HOST"); host != "" {
		cfg.Database.SQLServer.Host = host
	}
	if port := os.Getenv("SQLSERVER_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Database.SQLServer.Port = p
		}
	}
	if user := os.Getenv("SQLSERVER_USER"); user != "" {
		cfg.Database.SQLServer.Username = user
	}
	if password := os.Getenv("SQLSERVER_PASSWORD"); password != "" {
		cfg.Database.SQLServer.Password = password
	}
	if dbname := os.Getenv("SQLSERVER_DBNAME"); dbname != "" {
		cfg.Database.SQLServer.Database = dbname
	}

	// TDengine 配置
	if enabled := os.Getenv("TDENGINE_ENABLED"); enabled != "" {
		cfg.Database.TDengine.Enabled = strings.ToLower(enabled) == "true"
	}
	if host := os.Getenv("TDENGINE_HOST"); host != "" {
		cfg.Database.TDengine.Host = host
	}
	if port := os.Getenv("TDENGINE_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Database.TDengine.Port = p
		}
	}
	if user := os.Getenv("TDENGINE_USER"); user != "" {
		cfg.Database.TDengine.Username = user
	}
	if password := os.Getenv("TDENGINE_PASSWORD"); password != "" {
		cfg.Database.TDengine.Password = password
	}
	if dbname := os.Getenv("TDENGINE_DBNAME"); dbname != "" {
		cfg.Database.TDengine.Database = dbname
	}

	// Redis配置
	if host := os.Getenv("REDIS_HOST"); host != "" {
		cfg.Redis.Host = host
	}
	if port := os.Getenv("REDIS_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			cfg.Redis.Port = p
		}
	}
	if password := os.Getenv("REDIS_PASSWORD"); password != "" {
		cfg.Redis.Password = password
	}
	if db := os.Getenv("REDIS_DB"); db != "" {
		if d, err := strconv.Atoi(db); err == nil {
			cfg.Redis.Database = d
		}
	}

	// 前端配置
	if url := os.Getenv("FRONTEND_URL"); url != "" {
		cfg.Frontend.URL = url
	}

	// 后端配置
	if url := os.Getenv("BACKEND_PUBLIC_URL"); url != "" {
		cfg.Backend.PublicURL = url
	}

	// 钉钉配置
	if appKey := os.Getenv("DINGTALK_APP_KEY"); appKey != "" {
		cfg.DingTalk.AppKey = appKey
	}
	if appSecret := os.Getenv("DINGTALK_APP_SECRET"); appSecret != "" {
		cfg.DingTalk.AppSecret = appSecret
	}
	if corpID := os.Getenv("DINGTALK_CORP_ID"); corpID != "" {
		cfg.DingTalk.CorpID = corpID
	}
}

// validateConfig 验证配置
func validateConfig(cfg *Config) error {
	if cfg.Database.PostgreSQL.Host == "" {
		return fmt.Errorf("数据库主机地址不能为空")
	}
	if cfg.Database.PostgreSQL.Port == 0 {
		return fmt.Errorf("数据库端口不能为空")
	}
	if cfg.Database.PostgreSQL.Username == "" {
		return fmt.Errorf("数据库用户名不能为空")
	}
	if cfg.Database.PostgreSQL.Database == "" {
		return fmt.Errorf("数据库名称不能为空")
	}

	// SQL Server 可选校验：仅在启用时验证必填字段
	if cfg.Database.SQLServer.Enabled {
		if cfg.Database.SQLServer.Host == "" {
			return fmt.Errorf("SQL Server主机地址不能为空")
		}
		if cfg.Database.SQLServer.Port == 0 {
			return fmt.Errorf("SQL Server端口不能为空")
		}
		if cfg.Database.SQLServer.Username == "" {
			return fmt.Errorf("SQL Server用户名不能为空")
		}
		if cfg.Database.SQLServer.Database == "" {
			return fmt.Errorf("SQL Server数据库名称不能为空")
		}
	}

	// TDengine 可选校验：仅在启用时验证必填字段（database 可空，启动后 SHOW DATABASES 再定）
	if cfg.Database.TDengine.Enabled {
		if cfg.Database.TDengine.Host == "" {
			return fmt.Errorf("TDengine主机地址不能为空")
		}
		if cfg.Database.TDengine.Port == 0 {
			return fmt.Errorf("TDengine端口不能为空")
		}
		if cfg.Database.TDengine.Username == "" {
			return fmt.Errorf("TDengine用户名不能为空")
		}
	}

	return nil
}

// GetRESTURL 获取 TDengine REST SQL 接口地址
func (c *TDengineConfig) GetRESTURL() string {
	return fmt.Sprintf("http://%s:%d/rest/sql", c.Host, c.Port)
}

// GetRESTURLWithDB 获取指定库的 TDengine REST SQL 接口地址
func (c *TDengineConfig) GetRESTURLWithDB() string {
	if c.Database == "" {
		return c.GetRESTURL()
	}
	return fmt.Sprintf("http://%s:%d/rest/sql/%s", c.Host, c.Port, c.Database)
}

// GetDSN 获取数据库连接字符串
func (c *PostgreSQLConfig) GetDSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		c.Host, c.Port, c.Username, c.Password, c.Database, c.SSLMode, c.Timezone)
}

// GetAddr 获取Redis地址
func (c *RedisConfig) GetAddr() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}

// GetRedisDB 获取Redis数据库编号
func (c *RedisConfig) GetRedisDB() int {
	return c.Database
}

// GetDSN 获取SQL Server连接字符串
func (c *SQLServerConfig) GetDSN() string {
	return fmt.Sprintf("sqlserver://%s:%s@%s:%d?database=%s&encrypt=disable",
		c.Username, c.Password, c.Host, c.Port, c.Database)
}

package configs

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	App       AppConfig       `mapstructure:"app"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Redis     RedisConfig     `mapstructure:"redis"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	Auction   AuctionConfig   `mapstructure:"auction"`
	Upload    UploadConfig    `mapstructure:"upload"`
	Scheduler SchedulerConfig `mapstructure:"scheduler"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
	Cache     CacheConfig     `mapstructure:"cache"`
}

type AppConfig struct {
	Env  string `mapstructure:"env"`
	Port int    `mapstructure:"port"`
	Name string `mapstructure:"name"`
}

type DatabaseConfig struct {
	Host               string `mapstructure:"host"`
	Port               int    `mapstructure:"port"`
	User               string `mapstructure:"user"`
	Password           string `mapstructure:"password"`
	Name               string `mapstructure:"name"`
	SSLMode            string `mapstructure:"sslmode"`
	MaxConnections     int    `mapstructure:"max_connections"`
	MaxIdleConnections int    `mapstructure:"max_idle_connections"`
}

func (d *DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

func (r *RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

type JWTConfig struct {
	AccessSecret  string        `mapstructure:"access_secret"`
	RefreshSecret string        `mapstructure:"refresh_secret"`
	AccessExpiry  time.Duration `mapstructure:"access_expiry"`
	RefreshExpiry time.Duration `mapstructure:"refresh_expiry"`
}

type AuctionConfig struct {
	ExtensionMinutes          int     `mapstructure:"extension_minutes"`
	ExtensionThresholdMinutes int     `mapstructure:"extension_threshold_minutes"`
	BidDepositAmount          float64 `mapstructure:"bid_deposit_amount"`
	PaymentDeadlineHours      int     `mapstructure:"payment_deadline_hours"`
	MaxWinnerFallbacks        int     `mapstructure:"max_winner_fallbacks"`
}

type SchedulerConfig struct {
	AuctionStartInterval string `mapstructure:"auction_start_interval"`
	AuctionFinishInterval string `mapstructure:"auction_finish_interval"`
	PaymentCheckInterval string `mapstructure:"payment_check_interval"`
	NotificationInterval string `mapstructure:"notification_interval"`
}

type RateLimitConfig struct {
	LoginLimit    int    `mapstructure:"login_limit"`
	LoginWindow   string `mapstructure:"login_window"`
	BidLimit      int    `mapstructure:"bid_limit"`
	BidWindow     string `mapstructure:"bid_window"`
	RegisterLimit int    `mapstructure:"register_limit"`
	RegisterWindow string `mapstructure:"register_window"`
}

type CacheConfig struct {
	AuctionListTTL   string `mapstructure:"auction_list_ttl"`
	AuctionDetailTTL string `mapstructure:"auction_detail_ttl"`
	TopAuctionsTTL   string `mapstructure:"top_auctions_ttl"`
	RegionsTTL       string `mapstructure:"regions_ttl"`
}

type UploadConfig struct {
	MaxFileSize       int64    `mapstructure:"max_file_size"`
	AllowedExtensions []string `mapstructure:"allowed_extensions"`
	UploadDir         string   `mapstructure:"upload_dir"`
}

func LoadConfig(path string) (*Config, error) {
	viper.SetConfigFile(path)
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	// Parse JWT durations from string
	accessExpiry, err := time.ParseDuration(viper.GetString("jwt.access_expiry"))
	if err != nil {
		return nil, fmt.Errorf("invalid jwt access_expiry: %w", err)
	}
	cfg.JWT.AccessExpiry = accessExpiry

	refreshExpiry, err := time.ParseDuration(viper.GetString("jwt.refresh_expiry"))
	if err != nil {
		return nil, fmt.Errorf("invalid jwt refresh_expiry: %w", err)
	}
	cfg.JWT.RefreshExpiry = refreshExpiry

	return &cfg, nil
}

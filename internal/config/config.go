package config

import (
	"github.com/caarlos0/env/v11"
)

var cfg *Config

type Config struct {
	Server     ServerConfig     `envPrefix:"SERVER_"`
	Store      StoreConfig      `envPrefix:"STORE_"`
	Cache      CacheConfig      `envPrefix:"CACHE_"`
	Logging    LoggingConfig    `envPrefix:"LOGGING_"`
	Auth       AuthConfig       `envPrefix:"AUTH_"`
	RateLimit  RateLimitConfig  `envPrefix:"RATE_LIMIT_"`
	Endpoints  EndpointsConfig  `envPrefix:"ENDPOINTS_"`
	KillSwitch KillSwitchConfig `envPrefix:"KILL_SWITCH_"`
	S3Backup   S3BackupConfig   `envPrefix:"S3_BACKUP_"`
	Shortener  ShortenerConfig  `envPrefix:"SHORTENER_"`
}

type ServerConfig struct {
	Port string `env:"PORT" envDefault:"8080"`
}

type StoreConfig struct {
	DBPath string `env:"DB_PATH" envDefault:"./data/links.db"`
}

type CacheConfig struct {
	UpperBound int `env:"UPPER_BOUND" envDefault:"10000"`
	LowerBound int `env:"LOWER_BOUND" envDefault:"8000"`
}

type LoggingConfig struct {
	FilePath   string `env:"FILE_PATH" envDefault:"./logs/server.log"`
	MaxSizeMB  int    `env:"MAX_SIZE_MB" envDefault:"20"`
	MaxBackups int    `env:"MAX_BACKUPS" envDefault:"10"`
	MaxAgeDays int    `env:"MAX_AGE_DAYS" envDefault:"7"`
	Compress   bool   `env:"COMPRESS" envDefault:"true"`
}

type AuthConfig struct {
	Token string `env:"TOKEN" envDefault:""`
}

type RateLimitConfig struct {
	GlobalRPM       int `env:"GLOBAL_RPM" envDefault:"1000"`
	GlobalBurst     int `env:"GLOBAL_BURST" envDefault:"1000"`
	RedirectRPM     int `env:"REDIRECT_RPM" envDefault:"120"`
	RedirectBurst   int `env:"REDIRECT_BURST" envDefault:"120"`
	CreateRPM       int `env:"CREATE_RPM" envDefault:"30"`
	CreateBurst     int `env:"CREATE_BURST" envDefault:"30"`
	KillSwitchRPM   int `env:"KILL_SWITCH_RPM" envDefault:"5"`
	KillSwitchBurst int `env:"KILL_SWITCH_BURST" envDefault:"5"`
}

type EndpointsConfig struct {
	RedirectEnabled   bool `env:"REDIRECT_ENABLED" envDefault:"true"`
	CreateEnabled     bool `env:"CREATE_ENABLED" envDefault:"true"`
	KillSwitchEnabled bool `env:"KILL_SWITCH_ENABLED" envDefault:"true"`
}

type KillSwitchConfig struct {
	On bool `env:"ON" envDefault:"false"`
}

type S3BackupConfig struct {
	Enabled   bool   `env:"ENABLED" envDefault:"false"`
	CronExpr  string `env:"CRON_EXPR" envDefault:"0 */6 * * *"`
	Bucket    string `env:"BUCKET" envDefault:""`
	KeyPrefix string `env:"KEY_PREFIX" envDefault:"backups/"`
	DBPath    string `env:"DB_PATH" envDefault:"./data/links.db"`
}

type ShortenerConfig struct {
	MinCustomShortLength int      `env:"MIN_CUSTOM_SHORT_LENGTH" envDefault:"5"`
	RandomShortLength    int      `env:"RANDOM_SHORT_LENGTH" envDefault:"6"`
	BlockedWords         []string `env:"BLOCKED_WORDS" envDefault:"about,exit,admin,login,api,new,kill" envSeparator:","`
}

func Load() error {
	c := &Config{}
	if err := env.Parse(c); err != nil {
		return err
	}
	cfg = c
	return nil
}

func Get() *Config {
	return cfg
}

// SetForTest sets the config for tests and returns a restore func. Call defer restore() in the test.
func SetForTest(c *Config) (restore func()) {
	prev := cfg
	cfg = c
	return func() { cfg = prev }
}

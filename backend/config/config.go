package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"os"
	"time"
)

type Config struct {
	App      AppConfig      `yaml:"app"`
	GRPC     GRPCConfig     `yaml:"grpc"`
	Postgres PostgresConfig `yaml:"postgres"`
	JWT      JWTConfig      `yaml:"jwt"`
	ML       MLConfig       `yaml:"ml"`
	SMSAero  SMSAeroConfig  `yaml:"sms_aero"`
	External ExternalConfig `yaml:"external"`
}

type AppConfig struct {
	Name string `yaml:"name"`
	Env  string `yaml:"env"`
}

type GRPCConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type PostgresConfig struct {
	Host            string        `yaml:"host"`
	Port            int           `yaml:"port"`
	Database        string        `yaml:"database"`
	User            string        `yaml:"user"`
	Password        string        `yaml:"password"`
	SSLMode         string        `yaml:"ssl_mode"`
	MaxOpenConns    int32         `yaml:"max_open_conns"`
	MinConns        int32         `yaml:"min_conns"`
	MaxConnLifetime time.Duration `yaml:"max_conn_lifetime"`
}

type JWTConfig struct {
	Secret             string        `yaml:"secret"`
	AccessTokenTTL     time.Duration `yaml:"access_token_ttl"`
	RefreshTokenTTL    time.Duration `yaml:"refresh_token_ttl"`
	RefreshTokenIssuer string        `yaml:"refresh_token_issuer"`
	AccessTokenIssuer  string        `yaml:"access_token_issuer"`
}

type MLConfig struct {
	Address string        `yaml:"address"`
	Timeout time.Duration `yaml:"timeout"`
}

type SMSAeroConfig struct {
	Enabled    bool          `yaml:"enabled"`
	Email      string        `yaml:"email"`
	APIKey     string        `yaml:"api_key"`
	SenderName string        `yaml:"sender_name"`
	Timeout    time.Duration `yaml:"timeout"`
}

type ExternalConfig struct {
	MVDAddress        string        `yaml:"mvd_address"`
	FSSPAddress       string        `yaml:"fssp_address"`
	BankruptcyAddress string        `yaml:"bankruptcy_address"`
	FNSAddress        string        `yaml:"fns_address"`
	BKIAddress        string        `yaml:"bki_address"`
	Timeout           time.Duration `yaml:"timeout"`
}

func MustLoad(path string) *Config {
	cfg, err := Load(path)
	if err != nil {
		panic(err)
	}
	return cfg
}

func Load(path string) (*Config, error) {
	if path == "" {
		return nil, fmt.Errorf("config path is empty")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config file %q: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal yaml config %q: %w", path, err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validate config %q: %w", path, err)
	}

	return &cfg, nil
}

func (c *Config) Validate() error {
	if c.App.Name == "" {
		return fmt.Errorf("app.name is required")
	}
	if c.App.Env == "" {
		return fmt.Errorf("app.env is required")
	}

	if c.GRPC.Host == "" {
		return fmt.Errorf("grpc.host is required")
	}
	if c.GRPC.Port <= 0 {
		return fmt.Errorf("grpc.port must be greater than 0")
	}

	if c.Postgres.Host == "" {
		return fmt.Errorf("postgres.host is required")
	}
	if c.Postgres.Port <= 0 {
		return fmt.Errorf("postgres.port must be greater than 0")
	}
	if c.Postgres.Database == "" {
		return fmt.Errorf("postgres.database is required")
	}
	if c.Postgres.User == "" {
		return fmt.Errorf("postgres.user is required")
	}
	if c.Postgres.SSLMode == "" {
		return fmt.Errorf("postgres.ssl_mode is required")
	}
	if c.Postgres.MaxOpenConns <= 0 {
		return fmt.Errorf("postgres.max_open_conns must be greater than 0")
	}
	if c.Postgres.MinConns < 0 {
		return fmt.Errorf("postgres.min_conns must be >= 0")
	}
	if c.Postgres.MaxConnLifetime <= 0 {
		return fmt.Errorf("postgres.max_conn_lifetime must be greater than 0")
	}

	if c.JWT.Secret == "" {
		return fmt.Errorf("jwt.secret is required")
	}
	if c.JWT.AccessTokenTTL <= 0 {
		return fmt.Errorf("jwt.access_token_ttl must be greater than 0")
	}
	if c.JWT.RefreshTokenTTL <= 0 {
		return fmt.Errorf("jwt.refresh_token_ttl must be greater than 0")
	}
	if c.JWT.AccessTokenIssuer == "" {
		return fmt.Errorf("jwt.access_token_issuer is required")
	}
	if c.JWT.RefreshTokenIssuer == "" {
		return fmt.Errorf("jwt.refresh_token_issuer is required")
	}

	if c.ML.Address == "" {
		return fmt.Errorf("ml.address is required")
	}
	if c.ML.Timeout <= 0 {
		return fmt.Errorf("ml.timeout must be greater than 0")
	}

	if c.SMSAero.Enabled {
		if c.SMSAero.Email == "" {
			return fmt.Errorf("sms_aero.email is required when sms_aero.enabled=true")
		}
		if c.SMSAero.APIKey == "" {
			return fmt.Errorf("sms_aero.api_key is required when sms_aero.enabled=true")
		}
		if c.SMSAero.Timeout <= 0 {
			return fmt.Errorf("sms_aero.timeout must be greater than 0 when sms_aero.enabled=true")
		}
	}

	if c.External.MVDAddress == "" {
		return fmt.Errorf("external.mvd_address is required")
	}
	if c.External.FSSPAddress == "" {
		return fmt.Errorf("external.fssp_address is required")
	}
	if c.External.BankruptcyAddress == "" {
		return fmt.Errorf("external.bankruptcy_address is required")
	}
	if c.External.FNSAddress == "" {
		return fmt.Errorf("external.fns_address is required")
	}
	if c.External.BKIAddress == "" {
		return fmt.Errorf("external.bki_address is required")
	}
	if c.External.Timeout <= 0 {
		return fmt.Errorf("external.timeout must be greater than 0")
	}

	return nil
}

package config

import (
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

var Cfg *Config = &Config{}

type Config struct {
	Postgres *PgsqlConfig   `yaml:"postgres"`
	Redis    *RedisConfig   `yaml:"redis"`
	Offline  *OfflineConfig `yaml:"offline"`
}

type PgsqlConfig struct {
	Host     string `yaml:"host"`
	Port     int64  `yaml:"port"`
	User     string `yaml:"user"`
	Password string `yaml:"password"`
	DBname   string `yaml:"dbname"`
}
type RedisConfig struct {
	Addr       string `yaml:"addr"`
	ClientName string `yaml:"client_name"`
	Username   string `yaml:"username"`
	Password   string `yaml:"password"`
	DB         int    `yaml:"db"`
}

type OfflineConfig struct {
	CheckPeriod time.Duration `yaml:"check_period"`
	KickTimeout time.Duration `yaml:"kick_timeout"`
	HotTimeout  time.Duration `yaml:"hot_timeout"`
}

func (c *Config) Init(path string) error {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(bytes, c)
}

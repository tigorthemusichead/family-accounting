package config

import (
	"fmt"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type AuthConfig struct {
	RootAdminEmail    string        `mapstructure:"root_admin_email"`
	RootAdminPassword string        `mapstructure:"root_admin_password"`
	JWTSecret         string        `mapstructure:"jwt_secret"`
	JwtTtlHours       time.Duration `mapstructure:"jwt_ttl_hours"`
	JwtIssuer         string        `mapstructure:"jwt_issuer"`
}

type ServerConfig struct {
	Port int `mapstructure:"port"`
}

type Config struct {
	Auth   AuthConfig   `mapstructure:"auth"`
	Server ServerConfig `mapstructure:"server"`
}

func LoadConfig() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, err
	}

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}
	//viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}
	return &cfg, nil
}

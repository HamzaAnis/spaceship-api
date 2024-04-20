package config

import (
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	Env           string `mapstructure:"ENV"`
	MySqlHost     string `mapstructure:"MYSQL_HOST"`
	MySqlPort     int    `mapstructure:"MYSQL_PORT"`
	MySqlDBName   string `mapstructure:"MYSQL_DB"`
	MySqlUser     string `mapstructure:"MYSQL_USER"`
	MySqlPassword string `mapstructure:"MYSQL_PASSWORD"`
	ServerPort    string `mapstructure:"SERVER_PORT"`
	JwtSecret     string `mapstructure:"JWT_SECRET"`
	DsnSentry     string `mapstructure:"DSN_SENTRY"`
}

var Cfg Config

func LoadConfig() error {
	viper.AddConfigPath("./")
	if os.Getenv("ENV") == "prod" {
		viper.SetConfigName(".env.prod")
	} else if os.Getenv("ENV") == "staging" {
		viper.SetConfigName(".env.staging")
	} else {
		viper.SetConfigName(".env.dev")
	}
	viper.SetConfigType("env")
	err := viper.ReadInConfig()
	viper.AutomaticEnv()
	if err != nil {
		return err
	}
	err = viper.Unmarshal(&Cfg)
	return err
}

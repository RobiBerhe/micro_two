package config

import (
	"github.com/spf13/viper"
)

type Config struct {
	Port              string `mapstructure:"PORT"`
	DBUrl             string `mapstructure:"DB_URL"`
	LogLevel          string `mapstructure:"LOG_LEVEL"`
	UserServiceUrl    string `mapstructure:"USER_SERVICE_URL"`
	ProductServiceUrl string `mapstructure:"PRODUCT_SERVICE_URL"`
	OrderServiceUrl   string `mapstructure:"ORDER_SERVICE_URL"`
}

func LoadConfig(path string) (config Config, err error) {
	viper.AddConfigPath(path)
	viper.SetConfigName("app")
	viper.SetConfigType("env")

	viper.AutomaticEnv()

	// Explicitly bind environment variables so Unmarshal works without a config file
	_ = viper.BindEnv("PORT")
	_ = viper.BindEnv("DB_URL")
	_ = viper.BindEnv("LOG_LEVEL")
	_ = viper.BindEnv("USER_SERVICE_URL")
	_ = viper.BindEnv("PRODUCT_SERVICE_URL")
	_ = viper.BindEnv("ORDER_SERVICE_URL")

	err = viper.ReadInConfig()
	if err != nil {
		// It's okay if config file doesn't exist, we can rely on env vars
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return
		}
	}

	err = viper.Unmarshal(&config)
	return
}

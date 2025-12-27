package config

import "github.com/spf13/viper"

type App struct {
	AppEnv  string `json:"app_env"`
	AppPort string `json:"app_port"`

	JwtScretKey string `json:"jwt_secret_key"`
	JwtIssuer   string `json:"jwt_issuer"`
}

type PostgresSQL struct {
	DBPort     string `json:"db_port"`
	DBName     string `json:"db_name"`
	DBHost     string `json:"db_host"`
	DBUser     string `json:"db_user"`
	DBPassword string `json:"db_password"`
	DBMaxOpen  int    `json:"db_max_open"`
	DBMaxIdle  int    `json:"db_max_idle"`
}

type Config struct {
	App         App
	PostgresSQL PostgresSQL
}

func NewConfig() *Config {
	return &Config{
		App: App{
			AppEnv:  viper.GetString("APP_ENV"),
			AppPort: viper.GetString("APP_PORT"),

			JwtScretKey: viper.GetString("JWT_SECRET_KEY"),
			JwtIssuer:   viper.GetString("JWT_ISSUER"),
		},
		PostgresSQL: PostgresSQL{
			DBPort:     viper.GetString("DATABASE_PORT"),
			DBName:     viper.GetString("DATABASE_NAME"),
			DBUser:     viper.GetString("DATABASE_USER"),
			DBHost:     viper.GetString("DATABASE_HOST"),
			DBPassword: viper.GetString("DATABASE_PASSWORD"),
			DBMaxOpen:  viper.GetInt("DATABASE_MAX_OPEN_CONNECTION"),
			DBMaxIdle:  viper.GetInt("DATABASE_MAX_IDLE_CONNECTION"),
		},
	}
}

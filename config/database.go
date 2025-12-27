package config

import (
	"fmt"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Postgres struct {
	DB *gorm.DB
}

func (cfg Config) ConnectionPostgres() (*Postgres, error) {
	dbConnString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		cfg.PostgresSQL.DBUser,
		cfg.PostgresSQL.DBPassword,
		cfg.PostgresSQL.DBHost,
		cfg.PostgresSQL.DBPort,
		cfg.PostgresSQL.DBName,
	)
	db, err := gorm.Open(postgres.Open(dbConnString), &gorm.Config{})
	if err != nil {
		log.Error().Err(err).Msg("[ConnectionPostgres - 1] Failed to connect database " + cfg.PostgresSQL.DBHost)
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Error().Err(err).Msg("[ConnectionPostgres - 1] Failed to get database connection")
		return nil, err
	}

	sqlDB.SetMaxIdleConns(cfg.PostgresSQL.DBMaxIdle)
	sqlDB.SetMaxOpenConns(cfg.PostgresSQL.DBMaxOpen)

	return &Postgres{DB: db}, nil
}

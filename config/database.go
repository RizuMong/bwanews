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
	dbConnString := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=require",
		cfg.Psql.Host,
		cfg.Psql.User,
		cfg.Psql.Password,
		cfg.Psql.DbName,
		cfg.Psql.Port,
	)

	db, err := gorm.Open(postgres.Open(dbConnString), &gorm.Config{})

	if err != nil {
		log.Error().Err(err).Msg("Failed to connect to database" + cfg.Psql.Host)
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Error().Err(err).Msg("Failed to get database connection")
		return nil, err
	}

	sqlDB.SetMaxOpenConns(cfg.Psql.DbMaxOpen)
	sqlDB.SetMaxIdleConns(cfg.Psql.DbMaxIdle)
	log.Info().Msg("Connected to PostgreSQL database successfully")

	return &Postgres{DB: db}, nil
}

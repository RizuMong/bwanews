package app

import (
	"bwanews/config"
	"github.com/rs/zerolog/log"
)

func RunServer() {
	cfg := config.NewConfig()
	_, err := cfg.ConnectionPostgres()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
		return
	}
}

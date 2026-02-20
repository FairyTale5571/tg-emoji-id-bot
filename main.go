package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"

	"github.com/fairytale5571/tg-emoji-id-bot/bot"
	"github.com/fairytale5571/tg-emoji-id-bot/i18n"
	"github.com/fairytale5571/tg-emoji-id-bot/logger"
	"github.com/fairytale5571/tg-emoji-id-bot/provider"
	"github.com/fairytale5571/tg-emoji-id-bot/repository"
)

func main() {
	log := logger.Init()
	logger.SetGlobal(log)

	token := os.Getenv("TELEGRAM_BOT_TOKEN")
	if token == "" {
		log.Fatal().Msg("TELEGRAM_BOT_TOKEN environment variable not set")
	}

	db, err := provider.NewSqliteDB()
	if err != nil {
		log.Fatal().Err(err).Msg("database init failed")
	}

	translations, err := i18n.New("i18n")
	if err != nil {
		log.Fatal().Err(err).Msg("i18n init failed")
	}

	repo := repository.NewRepository(db)

	var adminID int64
	if s := os.Getenv("ADMIN_ID"); s != "" {
		if id, err := strconv.ParseInt(s, 10, 64); err == nil {
			adminID = id
		}
	}

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()

	_, err = bot.NewBot(ctx, token, log, translations, repo, adminID)
	if err != nil {
		log.Fatal().Err(err).Msg("bot init failed")
	}

	log.Info().Msg("bot started")
	<-ctx.Done()
	log.Info().Msg("shutting down")
}

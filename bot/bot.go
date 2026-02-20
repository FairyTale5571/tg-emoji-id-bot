package bot

import (
	"context"
	"os"
	"runtime"

	"github.com/fairytale5571/tg-emoji-id-bot/handlers"
	"github.com/fairytale5571/tg-emoji-id-bot/i18n"
	"github.com/fairytale5571/tg-emoji-id-bot/repository"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/rs/zerolog"
)

func NewBot(ctx context.Context, token string, log zerolog.Logger, i *i18n.I18n, repo *repository.Repository, adminID int64) (*bot.Bot, error) {
	opts := []bot.Option{
		bot.WithWorkers(runtime.NumCPU()),
		bot.WithWebhookSecretToken(os.Getenv("SECRET_TOKEN")),
		bot.WithDefaultHandler(func(ctx context.Context, b *bot.Bot, update *models.Update) {}),
		bot.WithMiddlewares(handlers.UpdateUserActivity(log, repo)),
	}

	b, err := bot.New(token, opts...)
	if err != nil {
		return nil, err
	}

	b.RegisterHandler(bot.HandlerTypeMessageText, "/start", bot.MatchTypeExact, handlers.HandleStart(log, i))
	b.RegisterHandler(bot.HandlerTypeMessageText, "/stats", bot.MatchTypeExact, handlers.HandleStats(log, repo, i, adminID))
	b.RegisterHandlerMatchFunc(handlers.MatchCustomEmoji, handlers.HandleMessage(log, i))
	b.RegisterHandlerMatchFunc(handlers.MatchDefault, handlers.HandleDefault(log, i))

	b.RegisterHandlerMatchFunc(func(update *models.Update) bool {
		return update.MyChatMember != nil
	}, handlers.HandleMyChatMember(log, repo))

	go b.Start(ctx)

	return b, nil
}

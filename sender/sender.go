package sender

import (
	"context"
	"strings"

	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
)

const (
	maxMessageLen = 4096
	footer        = "\n\nBy @alex_tale with love ❤️"
)

// SendChunked splits text into parts of at most maxMessageLen chars (by newlines to avoid breaking HTML)
// and sends each part as a separate message. Appends footer to each message.
func SendChunked(ctx context.Context, b *bot.Bot, chatID int64, text string, parseMode models.ParseMode) error {
	maxContentLen := maxMessageLen - len(footer)
	chunks := splitIntoChunks(text, maxContentLen)
	for _, chunk := range chunks {
		msg := chunk + footer
		_, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID:    chatID,
			Text:      msg,
			ParseMode: parseMode,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// WithFooter appends the footer to text. Use for single messages.
func WithFooter(text string) string {
	return text + footer
}

// splitIntoChunks splits text into chunks of at most maxLen, breaking only at newline boundaries.
func splitIntoChunks(text string, maxLen int) []string {
	if len(text) <= maxLen {
		if text == "" {
			return nil
		}
		return []string{text}
	}
	lines := strings.Split(text, "\n")
	var chunks []string
	var current strings.Builder
	for _, line := range lines {
		lineWithNL := line + "\n"
		if current.Len()+len(lineWithNL) > maxLen {
			if current.Len() > 0 {
				chunk := strings.TrimSuffix(current.String(), "\n")
				chunks = append(chunks, chunk)
				current.Reset()
			}
			if len(lineWithNL) > maxLen {
				chunks = append(chunks, strings.TrimSuffix(lineWithNL, "\n"))
				continue
			}
		}
		current.WriteString(lineWithNL)
	}
	if current.Len() > 0 {
		chunks = append(chunks, strings.TrimSuffix(current.String(), "\n"))
	}
	return chunks
}

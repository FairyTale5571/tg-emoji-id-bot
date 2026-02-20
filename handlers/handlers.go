package handlers

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/fairytale5571/tg-emoji-id-bot/domain"
	"github.com/fairytale5571/tg-emoji-id-bot/i18n"
	"github.com/fairytale5571/tg-emoji-id-bot/repository"
	"github.com/fairytale5571/tg-emoji-id-bot/sender"
	"github.com/go-telegram/bot"
	"github.com/go-telegram/bot/models"
	"github.com/rs/zerolog"
)

var addEmojiLinkRe = regexp.MustCompile(`(?:t\.me|telegram\.me|telegram\.dog)/addemoji/([A-Za-z0-9_]+)`)

// parseAddEmojiLink extracts emoji set name from t.me/addemoji/Name or telegram.me/addemoji/Name.
func parseAddEmojiLink(text string) (name string, ok bool) {
	if text == "" {
		return "", false
	}
	m := addEmojiLinkRe.FindStringSubmatch(text)
	if len(m) < 2 {
		return "", false
	}
	return m[1], true
}

// extractAddEmojiSetName gets addemoji set name from message text, caption, or link entities.
// When Telegram sends a shared link, the URL may be in entity.URL (text_link) or in the text (url entity).
func extractAddEmojiSetName(msg *models.Message) (name string, ok bool) {
	if name, ok = parseAddEmojiLink(msg.Text); ok {
		return name, true
	}
	if name, ok = parseAddEmojiLink(msg.Caption); ok {
		return name, true
	}
	for _, e := range msg.Entities {
		if e.Type == models.MessageEntityTypeTextLink && e.URL != "" {
			if name, ok = parseAddEmojiLink(e.URL); ok {
				return name, true
			}
		}
		if e.Type == models.MessageEntityTypeURL {
			urlText := utf16Slice(msg.Text, e.Offset, e.Length)
			if name, ok = parseAddEmojiLink(urlText); ok {
				return name, true
			}
		}
	}
	for _, e := range msg.CaptionEntities {
		if e.Type == models.MessageEntityTypeTextLink && e.URL != "" {
			if name, ok = parseAddEmojiLink(e.URL); ok {
				return name, true
			}
		}
		if e.Type == models.MessageEntityTypeURL {
			urlText := utf16Slice(msg.Caption, e.Offset, e.Length)
			if name, ok = parseAddEmojiLink(urlText); ok {
				return name, true
			}
		}
	}
	return "", false
}

// utf16OffsetToByte returns the byte index in s for the given UTF-16 offset.
// Telegram API uses UTF-16 code units for entity offset/length.
func utf16OffsetToByte(s string, utf16Pos int) int {
	var utf16Count int
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError {
			break
		}
		if utf16Count >= utf16Pos {
			return i
		}
		if r < 0x10000 {
			utf16Count++
		} else {
			utf16Count += 2
		}
		i += size
	}
	return len(s)
}

// utf16Slice returns substring by UTF-16 offset/length (Telegram API).
func utf16Slice(s string, offset, length int) string {
	start := utf16OffsetToByte(s, offset)
	end := utf16OffsetToByte(s, offset+length)
	if start >= len(s) || end > len(s) {
		return ""
	}
	return s[start:end]
}

type emojiItem struct {
	Emoji         string
	ID            string
	IsCustomEmoji bool
}

// UpdateUserActivity middleware updates LastTouch for any message with From.
func UpdateUserActivity(log zerolog.Logger, repo *repository.Repository) bot.Middleware {
	return func(next bot.HandlerFunc) bot.HandlerFunc {
		return func(ctx context.Context, b *bot.Bot, update *models.Update) {
			next(ctx, b, update)
			msg := getMessage(update)
			if msg != nil && msg.From != nil && repo != nil {
				u := toDomainUser(msg.From)
				if err := repo.RegisterOrUpdateUser(ctx, u); err != nil {
					log.Warn().Err(err).Int64("user_id", u.ID).Msg("RegisterOrUpdateUser failed")
				}
			}
		}
	}
}

// HandleStart returns handler for /start command.
func HandleStart(log zerolog.Logger, i *i18n.I18n) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		msg := getMessage(update)
		if msg == nil {
			return
		}
		lang := i18n.GetLangFromCode(getLanguageCode(msg))
		if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: msg.Chat.ID,
			Text:   sender.WithFooter(i.T(lang, "welcome")),
		}); err != nil {
			log.Error().Err(err).Int64("chat_id", msg.Chat.ID).Msg("send welcome")
		}
	}
}

// HandleStats returns handler for /stats command (admin only).
func HandleStats(log zerolog.Logger, repo *repository.Repository, i *i18n.I18n, adminID int64) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		msg := getMessage(update)
		if msg == nil || msg.From == nil {
			return
		}
		lang := i18n.GetLangFromCode(getLanguageCode(msg))
		if adminID == 0 {
			log.Warn().Msg("ADMIN_ID not configured, /stats ignored")
			return
		}
		if msg.From.ID != adminID {
			if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
				ChatID: msg.Chat.ID,
				Text:   sender.WithFooter(i.T(lang, "stats_denied")),
			}); err != nil {
				log.Error().Err(err).Int64("chat_id", msg.Chat.ID).Msg("send stats_denied")
			}
			return
		}
		s, err := repo.GetStats(ctx)
		if err != nil {
			log.Error().Err(err).Msg("GetStats failed")
			return
		}
		body := fmt.Sprintf("%s\n\nTotal users: %d\nActive: %d | Blocked: %d\nNew (24h): %d | New (7d): %d\nActive (24h): %d | Active (7d): %d",
			i.T(lang, "stats_header"),
			s.TotalUsers, s.ActiveUsers, s.BlockedUsers,
			s.New24h, s.New7d, s.Active24h, s.Active7d)
		if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: msg.Chat.ID,
			Text:   sender.WithFooter(body),
		}); err != nil {
			log.Error().Err(err).Int64("chat_id", msg.Chat.ID).Msg("send stats")
		}
	}
}

// HandleMessage returns handler for messages with custom emojis.
func HandleMessage(log zerolog.Logger, i *i18n.I18n) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		msg := getMessage(update)
		if msg == nil {
			return
		}
		lang := i18n.GetLangFromCode(getLanguageCode(msg))

		// 1. Check for addemoji link in text, caption, or link entities
		if name, ok := extractAddEmojiSetName(msg); ok {
			stickerset, err := b.GetStickerSet(ctx, &bot.GetStickerSetParams{Name: name})
			if err != nil {
				log.Warn().Err(err).Str("name", name).Msg("GetStickerSet failed")
				if _, sendErr := b.SendMessage(ctx, &bot.SendMessageParams{
					ChatID: msg.Chat.ID,
					Text:   sender.WithFooter(i.T(lang, "emoji_set_error")),
				}); sendErr != nil {
					log.Error().Err(sendErr).Msg("send emoji_set_error")
				}
				return
			}
			items := stickerSetToEmojiItems(stickerset)
			if len(items) == 0 {
				if _, sendErr := b.SendMessage(ctx, &bot.SendMessageParams{
					ChatID: msg.Chat.ID,
					Text:   sender.WithFooter(i.T(lang, "emoji_set_error")),
				}); sendErr != nil {
					log.Error().Err(sendErr).Msg("send emoji_set_error")
				}
				return
			}
			header := i.Tf(lang, "emoji_set_header", name)
			body := buildEmojiListBody(header, items, i.T(lang, "file_id"))
			if err := sender.SendChunked(ctx, b, msg.Chat.ID, body, models.ParseModeHTML); err != nil {
				log.Error().Err(err).Int64("chat_id", msg.Chat.ID).Str("set", name).Msg("SendChunked failed")
			}
			return
		}

		// 2. Extract emojis from message entities/sticker
		items := extractCustomEmojis(msg)
		if len(items) == 0 {
			return
		}
		header := i.T(lang, "emoji_list_header")
		body := buildEmojiListBody(header, items, i.T(lang, "file_id"))
		if err := sender.SendChunked(ctx, b, msg.Chat.ID, body, models.ParseModeHTML); err != nil {
			log.Error().Err(err).Int64("chat_id", msg.Chat.ID).Msg("SendChunked failed")
		}
	}
}

func stickerSetToEmojiItems(set *models.StickerSet) []emojiItem {
	seen := make(map[string]bool)
	var items []emojiItem
	for _, s := range set.Stickers {
		emoji := s.Emoji
		if emoji == "" {
			emoji = "🖼"
		}
		if s.CustomEmojiID != "" && !seen[s.CustomEmojiID] {
			items = append(items, emojiItem{Emoji: emoji, ID: s.CustomEmojiID, IsCustomEmoji: true})
			seen[s.CustomEmojiID] = true
		} else if s.FileID != "" && !seen["file:"+s.FileID] {
			items = append(items, emojiItem{Emoji: emoji, ID: s.FileID, IsCustomEmoji: false})
			seen["file:"+s.FileID] = true
		}
	}
	return items
}

func buildEmojiListBody(header string, items []emojiItem, fileIDLabel string) string {
	var sb strings.Builder
	sb.WriteString(header)
	sb.WriteString("\n\n")
	for n, item := range items {
		var line string
		if item.IsCustomEmoji {
			line = fmt.Sprintf("%d. <tg-emoji emoji-id=\"%s\">%s</tg-emoji>: <code>%s</code>\n",
				n+1, item.ID, item.Emoji, item.ID)
		} else {
			line = fmt.Sprintf("%d. %s: %s <code>%s</code>\n",
				n+1, item.Emoji, fileIDLabel, item.ID)
		}
		sb.WriteString(line)
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

// MatchCustomEmoji returns true if update contains a message with custom emoji, sticker, or addemoji link.
func MatchCustomEmoji(update *models.Update) bool {
	msg := getMessage(update)
	if msg == nil {
		return false
	}
	if _, ok := extractAddEmojiSetName(msg); ok {
		return true
	}
	if msg.Sticker != nil {
		return true
	}
	return len(extractCustomEmojis(msg)) > 0
}

func getMessage(update *models.Update) *models.Message {
	if update.Message != nil {
		return update.Message
	}
	if update.EditedMessage != nil {
		return update.EditedMessage
	}
	if update.ChannelPost != nil {
		return update.ChannelPost
	}
	if update.EditedChannelPost != nil {
		return update.EditedChannelPost
	}
	return nil
}

func getLanguageCode(msg *models.Message) string {
	if msg.From != nil {
		return msg.From.LanguageCode
	}
	return "en"
}

func extractCustomEmojis(msg *models.Message) []emojiItem {
	seen := make(map[string]bool)
	var items []emojiItem

	// Entities from Text
	for _, e := range msg.Entities {
		if e.Type == models.MessageEntityTypeCustomEmoji && e.CustomEmojiID != "" && !seen[e.CustomEmojiID] {
			emoji := utf16Slice(msg.Text, e.Offset, e.Length)
			items = append(items, emojiItem{Emoji: emoji, ID: e.CustomEmojiID, IsCustomEmoji: true})
			seen[e.CustomEmojiID] = true
		}
	}
	// Entities from Caption
	for _, e := range msg.CaptionEntities {
		if e.Type == models.MessageEntityTypeCustomEmoji && e.CustomEmojiID != "" && !seen[e.CustomEmojiID] {
			emoji := utf16Slice(msg.Caption, e.Offset, e.Length)
			items = append(items, emojiItem{Emoji: emoji, ID: e.CustomEmojiID, IsCustomEmoji: true})
			seen[e.CustomEmojiID] = true
		}
	}
	// Sticker (custom emoji or regular)
	if msg.Sticker != nil {
		emoji := msg.Sticker.Emoji
		if emoji == "" {
			emoji = "🖼"
		}
		if msg.Sticker.CustomEmojiID != "" && !seen[msg.Sticker.CustomEmojiID] {
			items = append(items, emojiItem{Emoji: emoji, ID: msg.Sticker.CustomEmojiID, IsCustomEmoji: true})
			seen[msg.Sticker.CustomEmojiID] = true
		} else if msg.Sticker.FileID != "" && !seen["file:"+msg.Sticker.FileID] {
			items = append(items, emojiItem{Emoji: emoji, ID: msg.Sticker.FileID, IsCustomEmoji: false})
			seen["file:"+msg.Sticker.FileID] = true
		}
	}
	return items
}

// HandleDefault sends a hint when user sends a message without custom emoji.
func HandleDefault(log zerolog.Logger, i *i18n.I18n) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		msg := getMessage(update)
		if msg == nil {
			return
		}
		lang := i18n.GetLangFromCode(getLanguageCode(msg))
		if _, err := b.SendMessage(ctx, &bot.SendMessageParams{
			ChatID: msg.Chat.ID,
			Text:   sender.WithFooter(i.T(lang, "hint")),
		}); err != nil {
			log.Error().Err(err).Int64("chat_id", msg.Chat.ID).Msg("send hint")
		}
	}
}

// MatchDefault returns true for messages that are not /start, /stats and have no custom emoji.
func MatchDefault(update *models.Update) bool {
	msg := getMessage(update)
	if msg == nil {
		return false
	}
	if msg.Text == "/start" || msg.Text == "/stats" {
		return false
	}
	return !MatchCustomEmoji(update)
}

// chatStatusToUserStatus maps Telegram chat member status to our user status.
func chatStatusToUserStatus(t models.ChatMemberType) string {
	switch t {
	case models.ChatMemberTypeLeft, models.ChatMemberTypeBanned:
		return "blocked"
	default:
		return "active"
	}
}

// HandleMyChatMember handles bot chat member status updates (blocked/unblocked).
func HandleMyChatMember(log zerolog.Logger, repo *repository.Repository) bot.HandlerFunc {
	return func(ctx context.Context, b *bot.Bot, update *models.Update) {
		if update.MyChatMember == nil || repo == nil {
			return
		}
		m := update.MyChatMember
		if m.Chat.Type != models.ChatTypePrivate {
			return
		}
		userID := m.From.ID
		status := chatStatusToUserStatus(m.NewChatMember.Type)
		if err := repo.UpdateUserStatus(ctx, userID, status); err != nil {
			log.Warn().Err(err).Int64("user_id", userID).Str("status", status).Msg("UpdateUserStatus failed")
			return
		}
		log.Debug().Int64("user_id", userID).Str("status", status).Msg("user status updated")
	}
}

func toDomainUser(u *models.User) domain.User {
	lang := ""
	if u.LanguageCode != "" {
		lang = i18n.GetLangFromCode(u.LanguageCode)
	}
	return domain.User{
		ID:        u.ID,
		Username:  u.Username,
		FName:     u.FirstName,
		LName:     u.LastName,
		Status:    "active",
		Language:  lang,
		LastTouch: time.Now(),
	}
}

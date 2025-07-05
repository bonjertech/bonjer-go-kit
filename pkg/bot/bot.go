package bot

import (
	"github.com/bonjertech/bonjer-gokit/pkg/config"
	bot "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Bot struct {
	config      *config.Env
	TelegramBot *bot.BotAPI
}

func NewBot(cfg *config.Env, telegramBot *bot.BotAPI) *Bot {
	return &Bot{
		config:      cfg,
		TelegramBot: telegramBot,
	}
}

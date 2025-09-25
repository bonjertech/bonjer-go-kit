package bot

import (
	"errors"

	"github.com/bonjertech/bonjer-go-kit/pkg/config"
	bot "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func ConnectTelegram(cfg *config.Env) (telegramBot *bot.BotAPI, err error) {
	botToken := cfg.TelegramBotToken
	if botToken == "" {
		err = errors.New("invalid token telegram bot")
		return
	}

	telegramBot, err = bot.NewBotAPI(botToken)
	if err != nil {
		err = errors.New("failed create instance telegram bot")
		return
	}

	telegramBot.Debug = cfg.AppDebug

	return
}

func (pkg *Bot) TelegramSendMessage(message string) (err error) {
	messageConfig := bot.NewMessage(int64(pkg.config.TelegramBotChatId), message)
	_, err = pkg.TelegramBot.Send(messageConfig)
	return
}

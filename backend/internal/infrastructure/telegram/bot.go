package telegram

import (
	_ "embed"
	"log"

	tgbotapi "github.com/OvyFlash/telegram-bot-api"
)

//go:embed logo.png
var logoBytes []byte

// Bot handles Telegram bot updates via long polling.
type Bot struct {
	api        *tgbotapi.BotAPI
	tmaBaseURL string // base URL of the Mini App, e.g. "https://aromatype.example.com"
}

// NewBot creates a Bot instance and verifies the token with Telegram.
func NewBot(token, tmaBaseURL string) (*Bot, error) {
	api, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, err
	}
	log.Printf("Telegram bot авторизован как @%s", api.Self.UserName)
	return &Bot{api: api, tmaBaseURL: tmaBaseURL}, nil
}

// Start runs long-polling in a blocking loop. Call in a goroutine.
func (b *Bot) Start() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	for update := range b.api.GetUpdatesChan(u) {
		if update.Message == nil {
			continue
		}
		if update.Message.IsCommand() && update.Message.Command() == "start" {
			b.handleStart(update.Message.Chat.ID)
		}
	}
}

const welcomeText = "Добро пожаловать в AromaType!\n" +
	"Определи свой уникальный аромотип на основе биологии твоей кожи, " +
	"или сразу перейди в каталог ароматов."

func webAppBtn(text, url string) tgbotapi.InlineKeyboardButton {
	info := tgbotapi.WebAppInfo{URL: url}
	return tgbotapi.InlineKeyboardButton{
		Text:   text,
		WebApp: &info,
	}
}

func (b *Bot) handleStart(chatID int64) {
	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			webAppBtn("Пройти опрос на аромотип", b.tmaBaseURL+"/aroma-type-survey"),
		),
		tgbotapi.NewInlineKeyboardRow(
			webAppBtn("Перейти в магазин", b.tmaBaseURL+"/?mode=shop"),
		),
	)

	photo := tgbotapi.NewPhoto(chatID, tgbotapi.FileBytes{
		Name:  "logo.png",
		Bytes: logoBytes,
	})
	photo.Caption = welcomeText
	photo.ReplyMarkup = keyboard

	if _, err := b.api.Send(photo); err != nil {
		log.Printf("Bot: /start photo to %d failed: %v", chatID, err)
	}
}

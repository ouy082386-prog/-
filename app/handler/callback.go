package handler

import (
	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func SendMenu(bot *tgbotapi.BotAPI, chatID int64) {

	keyboard := tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("💰 上分", "up"),
			tgbotapi.NewInlineKeyboardButtonData("💸 下分", "down"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("💳 余额", "balance"),
			tgbotapi.NewInlineKeyboardButtonData("📊 账单", "bill"),
		),
	)

	msg := tgbotapi.NewMessage(chatID, "📊 控制面板")
	msg.ReplyMarkup = keyboard
	bot.Send(msg)
}

func HandleCallback(bot *tgbotapi.BotAPI, c *tgbotapi.CallbackQuery) {

	switch c.Data {

	case "balance":
		bot.Send(tgbotapi.NewMessage(c.Message.Chat.ID, "输入：余额"))

	case "bill":
		bot.Send(tgbotapi.NewMessage(c.Message.Chat.ID, "输入：账单"))
	}
}
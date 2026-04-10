package handler

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"tg-bot/scheduler"
	"tg-bot/service"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

var admins = map[int64]bool{
	7689302641 : true,
}

func HandleMessage(bot *tgbotapi.BotAPI, msg *tgbotapi.Message) {

	if scheduler.StopUntil > time.Now().Unix() {
		bot.Send(tgbotapi.NewMessage(msg.Chat.ID, "⛔ 系统已暂停"))
		return
	}

	text := msg.Text
	user := msg.From

	// 菜单
	if text == "/menu" {
		SendMenu(bot, msg.Chat.ID)
		return
	}

	// 👉 @用户 上分500
	if strings.Contains(text, "上分") {

		amount := extractAmount(text)

		target := user
		if msg.ReplyToMessage != nil {
			target = msg.ReplyToMessage.From
		}

		final := amount * (1 - service.Fee)

		service.AddRecord(msg.Chat.ID, target.ID, target.UserName, final, "up")

		b := service.GetBalance(msg.Chat.ID, target.ID)

		bot.Send(tgbotapi.NewMessage(msg.Chat.ID,
			fmt.Sprintf("💰 @%s 上分 %.2f\n余额 %.2f",
				target.UserName, final, b)))
	}

	// 下分同理
	if strings.Contains(text, "下分") {

		amount := extractAmount(text)

		target := user
		if msg.ReplyToMessage != nil {
			target = msg.ReplyToMessage.From
		}

		service.AddRecord(msg.Chat.ID, target.ID, target.UserName, amount, "down")

		b := service.GetBalance(msg.Chat.ID, target.ID)

		bot.Send(tgbotapi.NewMessage(msg.Chat.ID,
			fmt.Sprintf("💸 @%s 下分 %.2f\n余额 %.2f",
				target.UserName, amount, b)))
	}

	// 余额
	if text == "余额" {
		b := service.GetBalance(msg.Chat.ID, user.ID)
		bot.Send(tgbotapi.NewMessage(msg.Chat.ID, fmt.Sprintf("余额 %.2f", b)))
	}

	// 账单
	if text == "账单" {
		bot.Send(tgbotapi.NewMessage(msg.Chat.ID,
			service.GetBill(msg.Chat.ID, user.ID)))
	}

	// 计算器
	if strings.ContainsAny(text, "+-*/") {
		res := service.Calc(text)
		bot.Send(tgbotapi.NewMessage(msg.Chat.ID,
			fmt.Sprintf("🧮 结果 %.2f", res)))
	}

	// 拉停
	if strings.HasPrefix(text, "/stop ") && admins[user.ID] {
		min, _ := strconv.Atoi(strings.Split(text, " ")[1])
		scheduler.StopUntil = time.Now().Unix() + int64(min*60)
		bot.Send(tgbotapi.NewMessage(msg.Chat.ID,
			fmt.Sprintf("⛔ 已暂停 %d 分钟", min)))
	}

	// 清空
if msg == "清空" {
	if admins[user.ID] {
		service.Clear(chatID)
		bot.Send(tgbotapi.NewMessage(chatID, "✅ 已清空账单"))
	} else {
		bot.Send(tgbotapi.NewMessage(chatID, "❌ 无权限"))
	}
}
func extractAmount(text string) float64 {
	arr := strings.Fields(text)
	for _, v := range arr {
		f, err := strconv.ParseFloat(v, 64)
		if err == nil {
			return f
		}
	}
	return 0
}
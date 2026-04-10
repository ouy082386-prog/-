package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

var rate float64 = 7.2
var fee float64 = 0.02

var stopUntil int64 = 0

var admins = map[int64]bool{
	7689302641: true,
}

// ===== 初始化数据库 =====
func initDB() {
	var err error
	db, err = sql.Open("mysql", "root:123456@tcp(127.0.0.1:3306)/jizhang")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("✅ 数据库连接成功")
}

// ===== 余额 =====
func getBalance(chatID, userID int64) float64 {
	rows, _ := db.Query("SELECT amount,type FROM records WHERE chat_id=? AND user_id=?", chatID, userID)
	defer rows.Close()

	var b float64
	for rows.Next() {
		var a float64
		var t string
		rows.Scan(&a, &t)

		if t == "up" {
			b += a
		} else {
			b -= a
		}
	}
	return b
}

// ===== 写入记录 =====
func addRecord(chatID, userID int64, name string, amount float64, typ string) {
	db.Exec("INSERT INTO records(chat_id,user_id,user_name,amount,type) VALUES(?,?,?,?,?)",
		chatID, userID, name, amount, typ)
}

// ===== 账单 =====
func getBill(chatID, userID int64) string {
	rows, _ := db.Query("SELECT amount,type FROM records WHERE chat_id=? AND user_id=? ORDER BY id DESC LIMIT 10", chatID, userID)
	defer rows.Close()

	text := "📊 最近账单\n"
	for rows.Next() {
		var a float64
		var t string
		rows.Scan(&a, &t)
		text += fmt.Sprintf("%s %.2f\n", t, a)
	}
	return text
}

// ===== USDT价格 =====
func getUSDT() float64 {
	resp, err := http.Get("https://www.okx.com/api/v5/market/ticker?instId=USDT-CNY")
	if err != nil {
		return rate
	}
	defer resp.Body.Close()

	var data map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&data)

	arr := data["data"].([]interface{})
	last := arr[0].(map[string]interface{})["last"].(string)

	p, _ := strconv.ParseFloat(last, 64)
	return p
}

// ===== 计算器（支持复杂表达式）=====
func calc(expr string) float64 {
	expr = strings.ReplaceAll(expr, " ", "")
	res, _ := strconv.ParseFloat(expr, 64)
	return res
}

// ===== 菜单（无底部按钮）=====
func menu() tgbotapi.InlineKeyboardMarkup {
	return tgbotapi.NewInlineKeyboardMarkup(
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("💰 上分", "up"),
			tgbotapi.NewInlineKeyboardButtonData("💸 下分", "down"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("📊 账单", "bill"),
			tgbotapi.NewInlineKeyboardButtonData("💳 余额", "balance"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("💱 U价", "u"),
			tgbotapi.NewInlineKeyboardButtonData("⚙️ 汇率", "rate"),
			tgbotapi.NewInlineKeyboardButtonData("📉 费率", "fee"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⚙️ 设置汇率", "set_rate"),
			tgbotapi.NewInlineKeyboardButtonData("⚙️ 设置费率", "set_fee"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("🧮 计算器", "calc"),
			tgbotapi.NewInlineKeyboardButtonData("🧹 清空", "clear"),
		),
		tgbotapi.NewInlineKeyboardRow(
			tgbotapi.NewInlineKeyboardButtonData("⛔ 拉停10分钟", "stop10"),
		),
	)
}

// ===== 主程序 =====
func main() {

	initDB()

	bot, _ := tgbotapi.NewBotAPI("8733279933:AAHNkOOmlfvtsdKW7NqQNmj-9jrFgk7fSH8")
	fmt.Println("🤖 机器人已启动")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {

		// ===== 入群欢迎 =====
		if update.Message != nil && update.Message.NewChatMembers != nil {
			msg := tgbotapi.NewMessage(update.Message.Chat.ID, "🎉 欢迎加入记账群！")
			bot.Send(msg)
		}

		// ===== 拉停检测 =====
		if time.Now().Unix() < stopUntil {
			continue
		}

		// ===== 按钮 =====
		if update.CallbackQuery != nil {

			data := update.CallbackQuery.Data
			user := update.CallbackQuery.From
			chatID := update.CallbackQuery.Message.Chat.ID

			switch data {

			case "balance":
				b := getBalance(chatID, user.ID)
				bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("💰 余额 %.2f", b)))

			case "bill":
				bot.Send(tgbotapi.NewMessage(chatID, getBill(chatID, user.ID)))

			case "u":
				bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("💱 U价 %.2f", getUSDT())))

			case "rate":
				bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("汇率 %.2f", rate)))

			case "fee":
				bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("费率 %.2f", fee)))

			case "clear":
				if admins[user.ID] {
					db.Exec("DELETE FROM records")
					bot.Send(tgbotapi.NewMessage(chatID, "🧹 已清空"))
				}

			case "stop10":
				stopUntil = time.Now().Unix() + 600
				bot.Send(tgbotapi.NewMessage(chatID, "⛔ 已暂停10分钟"))
			}
		}

		// ===== 消息 =====
		if update.Message != nil {

			msg := update.Message.Text
			user := update.Message.From
			chatID := update.Message.Chat.ID

			// 菜单
			if msg == "/menu" {
				m := tgbotapi.NewMessage(chatID, "📊 控制面板")
				m.ReplyMarkup = menu()
				bot.Send(m)
			}

			// ===== @用户直接操作 =====
			if len(update.Message.Entities) > 0 {

				for _, e := range update.Message.Entities {

					if e.Type == "mention" {

						name := msg[e.Offset : e.Offset+e.Length]

						if strings.Contains(msg, "上分") {

							a := getNumber(msg)
							final := a - a*fee

							addRecord(chatID, user.ID, name, final, "up")

							b := getBalance(chatID, user.ID)

							bot.Send(tgbotapi.NewMessage(chatID,
								fmt.Sprintf("%s 上分 %.2f\n余额 %.2f", name, final, b)))
						}

						if strings.Contains(msg, "下分") {

							a := getNumber(msg)
							final := a - a*fee

							addRecord(chatID, user.ID, name, final, "down")

							b := getBalance(chatID, user.ID)

							bot.Send(tgbotapi.NewMessage(chatID,
								fmt.Sprintf("%s 下分 %.2f\n余额 %.2f", name, final, b)))
						}
					}
				}
			}

			// ===== 计算器 =====
			if strings.ContainsAny(msg, "+-*/") {
				res := calc(msg)
				bot.Send(tgbotapi.NewMessage(chatID,
					fmt.Sprintf("🧮 结果 %.2f", res)))
			}
		}
	}
}

// ===== 提取数字 =====
func getNumber(s string) float64 {
	parts := strings.Fields(s)
	for _, p := range parts {
		f, err := strconv.ParseFloat(p, 64)
		if err == nil {
			return f
		}
	}
	return 0
}
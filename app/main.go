package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

// ===== 状态 =====
type State struct {
	Action string
	Target int64
}

var userState = make(map[int64]State)

var rate float64 = 7.2
var fee float64 = 0.02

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
	log.Println("✅ 数据库连接成功")
}

// ===== 防崩溃 =====
func safeRun(f func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Println("❌ 崩溃恢复:", r)
		}
	}()
	f()
}

// ===== 余额 =====
func getBalance(chatID, userID int64) float64 {
	rows, err := db.Query("SELECT amount,type FROM records WHERE chat_id=? AND user_id=?", chatID, userID)
	if err != nil {
		return 0
	}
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

// ===== 写记录 =====
func addRecord(chatID, userID int64, username string, amount float64, typ string) {
	db.Exec("INSERT INTO records(chat_id,user_id,user_name,amount,type) VALUES(?,?,?,?,?)",
		chatID, userID, username, amount, typ)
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

// ===== 清空 =====
func clearAll(chatID int64) {
	db.Exec("DELETE FROM records WHERE chat_id=?", chatID)
}

// ===== USDT =====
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

// ===== 计算器（支持 +-*/）=====
func calc(expr string) float64 {
	expr = strings.ReplaceAll(expr, " ", "")

	if strings.Contains(expr, "*") {
		p := strings.Split(expr, "*")
		a, _ := strconv.ParseFloat(p[0], 64)
		b, _ := strconv.ParseFloat(p[1], 64)
		return a * b
	}
	if strings.Contains(expr, "/") {
		p := strings.Split(expr, "/")
		a, _ := strconv.ParseFloat(p[0], 64)
		b, _ := strconv.ParseFloat(p[1], 64)
		return a / b
	}
	if strings.Contains(expr, "+") {
		p := strings.Split(expr, "+")
		a, _ := strconv.ParseFloat(p[0], 64)
		b, _ := strconv.ParseFloat(p[1], 64)
		return a + b
	}
	if strings.Contains(expr, "-") {
		p := strings.Split(expr, "-")
		a, _ := strconv.ParseFloat(p[0], 64)
		b, _ := strconv.ParseFloat(p[1], 64)
		return a - b
	}
	return 0
}

// ===== 菜单 =====
func sendMenu(bot *tgbotapi.BotAPI, chatID int64) {
	keyboard := tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("💰 上分"),
			tgbotapi.NewKeyboardButton("💸 下分"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("💳 余额"),
			tgbotapi.NewKeyboardButton("📊 账单"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("💱 U价"),
			tgbotapi.NewKeyboardButton("⚙️ 汇率"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("📉 费率"),
			tgbotapi.NewKeyboardButton("🧮 计算器"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("⚙️ 设置汇率"),
			tgbotapi.NewKeyboardButton("⚙️ 设置费率"),
		),
	)

	msg := tgbotapi.NewMessage(chatID, "📊 控制面板")
	msg.ReplyMarkup = keyboard
	bot.Send(msg)
}

// ===== 主程序 =====
func main() {

	initDB()

	bot, _ := tgbotapi.NewBotAPI("8733279933:AAHNkOOmlfvtsdKW7NqQNmj-9jrFgk7fSH8")

	log.Println("🚀 机器人已启动")

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		safeRun(func() {

			if update.Message != nil {

				msg := update.Message.Text
				user := update.Message.From
				chatID := update.Message.Chat.ID

				// ===== 菜单 =====
				if msg == "/menu" {
					sendMenu(bot, chatID)
				}

				// ===== 上分（@用户直接）=====
				if strings.Contains(msg, "上分") {

					var targetID int64 = user.ID
					var name = user.UserName

					if update.Message.Entities != nil {
						for _, e := range update.Message.Entities {
							if e.Type == "mention" {
								targetID = update.Message.ReplyToMessage.From.ID
								name = update.Message.ReplyToMessage.From.UserName
							}
						}
					}

					parts := strings.Split(msg, " ")
					if len(parts) >= 2 {
						amount, _ := strconv.ParseFloat(parts[1], 64)

						final := amount - amount*fee

						addRecord(chatID, targetID, name, final, "up")

						b := getBalance(chatID, targetID)

						bot.Send(tgbotapi.NewMessage(chatID,
							fmt.Sprintf("📈 @%s 上分 %.2f\n余额 %.2f", name, final, b)))
					}
				}

				// ===== 下分 =====
				if strings.Contains(msg, "下分") {
					parts := strings.Split(msg, " ")
					if len(parts) >= 2 {
						amount, _ := strconv.ParseFloat(parts[1], 64)

						final := amount - amount*fee

						addRecord(chatID, user.ID, user.UserName, final, "down")

						b := getBalance(chatID, user.ID)

						bot.Send(tgbotapi.NewMessage(chatID,
							fmt.Sprintf("📉 下分 %.2f\n余额 %.2f", final, b)))
					}
				}

				// ===== 查询 =====
				if msg == "余额" {
					b := getBalance(chatID, user.ID)
					bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("💰 %.2f", b)))
				}

				if msg == "账单" {
					bot.Send(tgbotapi.NewMessage(chatID, getBill(chatID, user.ID)))
				}

				if msg == "U价" {
					bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("💲 %.2f", getUSDT())))
				}

				if msg == "汇率" {
					bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("⚙️ %.2f", rate)))
				}

				if msg == "费率" {
					bot.Send(tgbotapi.NewMessage(chatID, fmt.Sprintf("📉 %.2f", fee)))
				}

				// ===== 设置 =====
				if msg == "设置汇率" && admins[user.ID] {
					userState[user.ID] = State{Action: "set_rate"}
					bot.Send(tgbotapi.NewMessage(chatID, "输入新汇率"))
				}

				if msg == "设置费率" && admins[user.ID] {
					userState[user.ID] = State{Action: "set_fee"}
					bot.Send(tgbotapi.NewMessage(chatID, "输入新费率"))
				}

				// ===== 清空 =====
				if msg == "清空" && admins[user.ID] {
					clearAll(chatID)
					bot.Send(tgbotapi.NewMessage(chatID, "🗑 已清空"))
				}

				// ===== 状态输入 =====
				state := userState[user.ID]

				if state.Action == "set_rate" {
					r, _ := strconv.ParseFloat(msg, 64)
					rate = r
					bot.Send(tgbotapi.NewMessage(chatID, "✅ 汇率已更新"))
					delete(userState, user.ID)
				}

				if state.Action == "set_fee" {
					f, _ := strconv.ParseFloat(msg, 64)
					fee = f
					bot.Send(tgbotapi.NewMessage(chatID, "✅ 费率已更新"))
					delete(userState, user.ID)
				}

				// ===== 计算器 =====
				if msg == "计算器" {
					userState[user.ID] = State{Action: "calc"}
					bot.Send(tgbotapi.NewMessage(chatID, "输入表达式"))
				}

				if state.Action == "calc" {
					res := calc(msg)
					bot.Send(tgbotapi.NewMessage(chatID,
						fmt.Sprintf("🧮 结果 %.2f", res)))
					delete(userState, user.ID)
				}
			}
		})
	}
}
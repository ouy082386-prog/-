package service

import (
	"fmt"
	"tg-bot/db"
)

func GetBill(chatID, userID int64) string {

	rows, _ := db.DB.Query(
		"SELECT amount,type FROM records WHERE chat_id=? AND user_id=? ORDER BY id DESC LIMIT 10",
		chatID, userID,
	)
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
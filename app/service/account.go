package service

import (
	"tg-bot/db"
)

func AddRecord(chatID, userID int64, name string, amount float64, typ string) {
	db.DB.Exec(
		"INSERT INTO records(chat_id,user_id,user_name,amount,type) VALUES(?,?,?,?,?)",
		chatID, userID, name, amount, typ,
	)
}

func GetBalance(chatID, userID int64) float64 {

	rows, err := db.DB.Query(
		"SELECT amount,type FROM records WHERE chat_id=? AND user_id=?",
		chatID, userID,
	)
	if err != nil {
		return 0
	}
	defer rows.Close()

	var total float64

	for rows.Next() {
		var a float64
		var t string
		rows.Scan(&a, &t)

		if t == "up" {
			total += a
		} else if t == "down" {
			total -= a
		}
	}

	return total
}
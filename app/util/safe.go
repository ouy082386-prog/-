package util

import "log"

func Recover() {
	if r := recover(); r != nil {
		log.Println("⚠️ 崩溃恢复:", r)
	}
}
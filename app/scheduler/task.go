package scheduler

import (
	"log"
	"time"
)

var StopUntil int64 = 0

func Start() {

	for {
		time.Sleep(1 * time.Minute)

		if StopUntil > 0 && time.Now().Unix() > StopUntil {
			StopUntil = 0
			log.Println("✅ 系统恢复")
		}
	}
}
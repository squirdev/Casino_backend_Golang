package utils

import (
	"fmt"
	"game/modules"
	"github.com/google/uuid"
	"github.com/levi380/contrib/helper"
	"time"
)

func RunStressTestSuit() {
	startTime := time.Now()
	progressChan := make(chan int, 1000)

	for i := 0; i < 100; i++ {
		go func() {
			for {
				for j := 0; j < 20; j++ {
					billNo := fmt.Sprintf("test-%v-%v", i, uuid.NewString())
					record := modules.GameRecord{
						GamingSite:     "",
						BillNoHashStr:  "",
						BillNoHash:     Xxhash(billNo, 0),
						BillNo:         billNo,
						PlatformBillNo: billNo,
						PlatformId:     "316",
						PlatformName:   "tpg",
						PlayerName:     "fat_44516720668371946",
						Uid:            "44516720668371946",
						Prefix:         "fat",
						Username:       "filbet_NstCkJ",
						Phone:          "9812343485",
						ParentUid:      "1",
						ParentName:     "",
						GameClass:      "3",
						GameName:       "777 Slot",
						GameCode:       "1_7",
						RoundId:        billNo,
						BetArea:        "",
						BetAmount:      "12.5",
						ValidBetAmount: "12.5",
						NetAmount:      "-5",
						BetTime:        time.Now().UnixMilli(),
						State:          1,
						Tester:         1,
						SettleTime:     time.Now().UnixMilli(),
						Detail:         "[]",
						CreatedAt:      time.Now().UnixMilli(),
						UpdatedAt:      time.Now().UnixMilli(),
						MongoRecordId:  0,
						PayoutAmount:   "",
						ShopId:         0,
						Domain:         "client-fat.filbet2025.com",
						//ChannelId:      0,
						Node: 2,
					}
					marshal, _ := helper.JsonMarshal(record)
					StreamXAdd("game_record", marshal)
					progressChan <- 1
					//time.Sleep(100 * time.Millisecond)
				}
			}
		}()
	}

	go func() {
		totalSent := 0
		for range progressChan {
			totalSent++
			if totalSent%(1000000) == 0 {
				elapsed := time.Since(startTime).Seconds()
				if elapsed > 0 {
					rate := float64(totalSent) / elapsed
					fmt.Printf("Stress Test Progress: %d messages sent, %.2f messages/sec\n", totalSent, rate)
					TgSend("Stress Test Progress: %d messages sent, %.2f messages/sec, start at%v, %v(s)", totalSent, rate, startTime.Format(time.DateTime), time.Since(startTime).Seconds())
				}
			}
		}
	}()
	fmt.Println("stress test start")
	select {}
}

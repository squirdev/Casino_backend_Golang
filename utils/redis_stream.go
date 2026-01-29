package utils

import (
	"context"
	"fmt"
	"game/modules"
	"github.com/levi380/contrib/helper"
	"github.com/redis/go-redis/v9"
	"time"
)

func StreamXAdd(topic string, data []byte) (string, error) {

	record := modules.GameRecordV2{}
	err := helper.JsonUnmarshal(data, &record)
	if err != nil {
		return "", err
	}
	if record.CreatedAt > 0 {
		record.CreatedTime = time.UnixMilli(record.CreatedAt).In(LocUTC8)
		data, err = helper.JsonMarshal(record)
		if err != nil {
			return "", err
		}
	}
	partition := modules.GetPartitionByVendor(record.PlatformName)
	_, err = modules.ProduceMessage(Prefix, modules.GameRecordV2Queue, data, modules.SetKafkaPartition(partition))
	if err != nil {
		TgSend("StreamXAdd.%v", err)
		fmt.Printf("StreamXAdd.ProduceMessage.err=%v\n", err)
		return "", err
	}

	return "", nil
}

func ProduceDispatchOrder(prefix, venueTag, billNo string, data []byte) {

	partition := modules.GetPartitionByVendor(venueTag)
	_, err := modules.ProduceMessage(prefix, modules.GameRecordDispatchQueue, data, modules.SetKafkaPartition(partition))
	if err != nil {
		TgSend("ProduceDispatchOrder.ERR %s %s %s %v", prefix, venueTag, billNo, err)
		fmt.Println("ProduceDispatchOrder.ERR", prefix, venueTag, billNo, err)
	}
}

const gameRecordProduceLockKey = "game-record:%v-%v-%v-%v-%v-%v-%v" //platform_name:bill_no:round_id:state:uid:bet_amount:net_amount

func GameRecordProduceLock(rds *redis.ClusterClient, record modules.GameRecord) error {

	ctx, cancel := context.WithTimeout(context.TODO(), 5*time.Second)
	defer cancel()
	key := fmt.Sprintf(gameRecordProduceLockKey, record.PlatformName, record.BillNo, record.RoundId, record.State, record.Uid, record.BetAmount, record.NetAmount)
	state, err := rds.SetNX(ctx, key, 1, time.Hour*24*3).Result()
	if err != nil || !state {
		if err == nil {
			err = fmt.Errorf("game record lock expired")
		}
		return err
	}
	return nil
}

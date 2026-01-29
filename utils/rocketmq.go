package utils

import (
	"fmt"
	"game/modules"

	"github.com/apache/rocketmq-clients/golang"
)

func RealtimeRebate(gr modules.GameRebate) {

	//if gr.State != 1 {
	//	return
	//}
	//
	//bytes, _ := helper.JsonMarshal(&gr)
	//err := RocketPublish(gr.Prefix+"_rebate_realtime", bytes)
	//if err != nil {
	//	fmt.Println("RocketPublish", gr.Prefix+"_rebate_realtime", err)
	//}
}

func RocketPublish(topic string, data []byte) (string, error) {

	if len(data) == 0 {
		return "", nil
	}
	if Producer == nil {
		fmt.Printf("RocketPublish: producer is nil, topic=%s\n", topic)
		return "", fmt.Errorf("rocketmq producer is not initialized")
	}

	fmt.Printf("RocketPublish: sending to topic=%s, data_len=%d\n", topic, len(data))
	_, err := Producer.Send(Ctx, &golang.Message{
		Topic: topic,
		Body:  data,
	})
	if err != nil {
		TgSend("Producer,%v,%v", topic, err)
		fmt.Printf("ProducerSendERR %s %s %s\n", topic, string(data), err)
		return "", err
	}

	return "", nil
}

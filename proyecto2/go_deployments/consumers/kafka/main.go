package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/go-redis/redis/v8"
	"github.com/segmentio/kafka-go"
)

var ctx = context.Background()

type kafkaMessage struct {
	Description string `json:"description"`
	Country     string `json:"country"`
	Weather     string `json:"weather"`
}

func main() {
	rdb := redis.NewClient(&redis.Options{
		Addr:     "valkey-service.bds.svc.cluster.local:6379",
		Password: "",
		DB:       0,
	})

	topic := "message"
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:     []string{"my-cluster-kafka-bootstrap:9092"},
		Topic:       topic,
		StartOffset: kafka.LastOffset,
		GroupID:     "my-group",
	})

	msgChan := make(chan kafkaMessage, 100)

	for i := 0; i < 5; i++ {
		go worker(rdb, msgChan, i)
	}

	for {
		m, err := r.ReadMessage(ctx)
		if err != nil {
			log.Printf("Error reading from Kafka: %v", err)
			continue
		}

		var msg kafkaMessage
		if err := json.Unmarshal(m.Value, &msg); err != nil {
			log.Printf("Error Unmarshal JSON: %v", err)
			continue
		}

		msgChan <- msg
	}
}

func worker(rdb *redis.Client, msgChan <-chan kafkaMessage, id int) {
	for msg := range msgChan {
		id, err := rdb.Incr(ctx, "counter:messages").Result()
		if err != nil {
			log.Printf("Error incremate counter: %v", err)
			continue
		}

		key := fmt.Sprintf("message:%d", id)
		_, err = rdb.HSet(ctx, key, map[string]interface{}{
			"Description": msg.Description,
			"Country":     msg.Country,
			"Weather":     msg.Weather,
		}).Result()
		if err != nil {
			log.Printf("Error writting in Valkey: %v", err)
			continue
		}

		_, err = rdb.HIncrBy(ctx, "counter:countries", msg.Country, 1).Result()
		if err != nil {
			log.Printf("Error counting countries: %v", err)
			continue
		}

		log.Printf("Message saved witch ID %d (Country: %s)", id, msg.Country)
	}

}

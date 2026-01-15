package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/rabbitmq/amqp091-go"
)

type rabbitMessage struct {
	Description string `json:"description"`
	Country     string `json:"country"`
	Weather     string `json:"weather"`
}

func main() {
	for {
		err := startConsumer()
		if err != nil {
			log.Printf("Error en consumidor: %v. Reintentando en 5s...", err)
			time.Sleep(5 * time.Second)
			continue
		}
		break
	}
}

func startConsumer() error {
	conn, err := amqp091.Dial("amqp://proyectorabbit:contrarabbit@rabbitmqdeploy:5672/")
	if err != nil {
		return fmt.Errorf("can't connect to RabbitMQ: %w", err)
	}
	defer conn.Close()

	rdb := redis.NewClient(&redis.Options{
		Addr:     "redis-service.bds.svc.cluster.local:6379",
		Password: "",
		DB:       0,
	})

	ch, err := conn.Channel()
	if err != nil {
		return fmt.Errorf("can't open the channel: %w", err)
	}
	defer ch.Close()

	q, err := ch.QueueDeclare(
		"message",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		return fmt.Errorf("error making queue: %w", err)
	}

	ch.Qos(1, 0, false)

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		return fmt.Errorf("error consuming: %w", err)
	}

	msgChan := make(chan rabbitMessage, 100)

	for i := 0; i < 5; i++ {
		go worker(rdb, msgChan, i)
	}

	log.Println("Esperando mensajes...")
	for d := range msgs {
		var m rabbitMessage
		err := json.Unmarshal(d.Body, &m)
		if err != nil {
			log.Printf("Error decoding JSON: %v", err)
			d.Nack(false, false)
			continue
		}
		d.Ack(false)
		msgChan <- m
	}
	return fmt.Errorf("message channel closed")
}

func worker(rdb *redis.Client, msgChan <-chan rabbitMessage, workerID int) {
	for msg := range msgChan {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)

		id, err := rdb.Incr(ctx, "counter:messages").Result()
		if err != nil {
			log.Printf("[Worker %d] Error incrementing counter: %v", workerID, err)
			cancel()
			continue
		}

		key := fmt.Sprintf("message:%d", id)
		_, err = rdb.HSet(ctx, key, map[string]interface{}{
			"Description": msg.Description,
			"Country":     msg.Country,
			"Weather":     msg.Weather,
			"Timestamp":   time.Now().Format(time.RFC3339),
		}).Result()
		if err != nil {
			log.Printf("[Worker %d] Error writing to Redis: %v", workerID, err)
			cancel()
			continue
		}

		_, err = rdb.HIncrBy(ctx, "counter:countries", msg.Country, 1).Result()
		if err != nil {
			log.Printf("[Worker %d] Error updating country counter: %v", workerID, err)
			cancel()
			continue
		}

		log.Printf("[Worker %d] Message saved with ID %d (Country: %s)", workerID, id, msg.Country)
		cancel()
	}
}

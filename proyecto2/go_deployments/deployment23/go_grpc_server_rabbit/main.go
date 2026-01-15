package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	message "go-server/protocol"
	"log"
	"net"

	"github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
)

var (
	port = flag.Int("port", 50051, "http service address") //debo cambiar el puerto a 50051 al deployear
)

type server struct {
	message.UnimplementedClientServiceServer
}

type rabbitMessage struct {
	Description string `json:"description"`
	Country     string `json:"country"`
	Weather     string `json:"weather"`
}

func produceMessage(in *message.WeatherRequest) error {
	conn, err := amqp091.Dial("amqp://proyectorabbit:contrarabbit@rabbitmqdeploy.rabbitmq.svc.cluster.local:5672/")
	if err != nil {
		log.Fatalf("Can't connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("Can't open the channel: %v", err)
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
		log.Fatalf("Error making queue: %v", err)
	}

	msg := rabbitMessage{
		Description: in.Description,
		Country:     in.Country,
		Weather:     in.Weather,
	}

	body, err := json.Marshal(msg)
	if err != nil {
		log.Fatalf("failed to marshal message: %v", err)
	}

	err = ch.Publish(
		"",
		q.Name,
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		})
	if err != nil {
		log.Fatalf("failed to write message: %v", err)
	}
	return nil
}
func (s *server) SendWeather(_ context.Context, in *message.WeatherRequest) (*message.ClientResponse, error) {

	err := produceMessage(in)
	if err != nil {
		return nil, err
	}

	return &message.ClientResponse{
		Succes: "true",
	}, nil
}

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	s := grpc.NewServer()
	message.RegisterClientServiceServer(s, &server{})
	log.Printf("Server is running on port %d", *port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}

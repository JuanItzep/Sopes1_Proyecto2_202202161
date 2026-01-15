package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	message "go-server/protocol"
	"log"
	"net"

	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
)

var (
	port = flag.Int("port", 50051, "http service address")
)

type server struct {
	message.UnimplementedClientServiceServer
	writer *kafka.Writer
}

type kafkaMessage struct {
	Description string `json:"description"`
	Country     string `json:"country"`
	Weather     string `json:"weather"`
}

func newServer() *server {
	writer := &kafka.Writer{
		Addr:         kafka.TCP("my-cluster-kafka-bootstrap.kafka.svc.cluster.local:9092"),
		Topic:        "message",
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireOne,
	}
	return &server{writer: writer}
}

func (s *server) SendWeather(ctx context.Context, in *message.WeatherRequest) (*message.ClientResponse, error) {
	log.Println("Recibido mensaje para Kafka")

	kmessage := kafkaMessage{
		Description: in.Description,
		Country:     in.Country,
		Weather:     in.Weather,
	}

	messageBytes, err := json.Marshal(kmessage)
	if err != nil {
		log.Println("Error al serializar mensaje:", err)
		return nil, err
	}

	a, _ := ctx.Deadline()
	log.Printf("Context deadline: %v", a)

	err = s.writer.WriteMessages(ctx, kafka.Message{
		Value: messageBytes,
	})

	if err != nil {
		log.Println("Error al enviar mensaje a Kafka:", err)
		return nil, err
	}

	log.Println("Mensaje enviado correctamente a Kafka")
	return &message.ClientResponse{Succes: "true"}, nil
}

func main() {
	flag.Parse()
	lis, err := net.Listen("tcp", fmt.Sprintf(":%d", *port))
	if err != nil {
		log.Fatalf("Fallo al escuchar: %v", err)
	}

	s := grpc.NewServer()
	kafkaServer := newServer()
	message.RegisterClientServiceServer(s, kafkaServer)

	log.Printf("Servidor Kafka gRPC corriendo en puerto %d", *port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Fallo al iniciar servidor: %v", err)
	}
}

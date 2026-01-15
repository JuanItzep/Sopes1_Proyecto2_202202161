package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	message "go-client/protocol"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Wheater struct {
	Description string `json:"description"`
	Country     string `json:"country"`
	Weather     string `json:"weather"`
}

var (
	addrkafka = flag.String("addrkafka", "grpc-server-kafka:50051", "http service address")
	addrabbit = flag.String("addrabbit", "grpc-server-rabbit:50051", "http service address")
)

func main() {

	http.HandleFunc("/message", messageHandler)

	log.Println("Servidor HTTP escuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func messageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSONError(w, http.StatusMethodNotAllowed, "Método no permitido")
		return
	}

	var body Wheater
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSONError(w, http.StatusBadRequest, "JSON inválido")
		return
	}

	connkafka, err := grpc.NewClient(*addrkafka, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Error conectando a gRPC Kafka")
		return
	}
	defer connkafka.Close()

	connrabbit, err := grpc.NewClient(*addrabbit, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		writeJSONError(w, http.StatusInternalServerError, "Error conectando a gRPC RabbitMQ")
		return
	}
	defer connrabbit.Close()

	clientKafka := message.NewClientServiceClient(connkafka)
	clientRabbit := message.NewClientServiceClient(connrabbit)

	ctxKafka, cancelKafka := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelKafka()

	ctxRabbit, cancelRabbit := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelRabbit()

	respKafka, err := clientKafka.SendWeather(ctxKafka, &message.WeatherRequest{
		Description: body.Description,
		Country:     body.Country,
		Weather:     body.Weather,
	})
	if err != nil {
		fmt.Printf("error desde Kafka gRPC: %s", err.Error())
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if respKafka.Succes != "true" {
		writeJSONError(w, http.StatusInternalServerError, "Kafka respondió con error")
		return
	}

	respRabbit, err := clientRabbit.SendWeather(ctxRabbit, &message.WeatherRequest{
		Description: body.Description,
		Country:     body.Country,
		Weather:     body.Weather,
	})
	if err != nil {
		fmt.Printf("error desde RabbitMQ gRPC: %s", err.Error())
		writeJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if respRabbit.Succes != "true" {
		writeJSONError(w, http.StatusInternalServerError, "RabbitMQ respondió con error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "success"})
}

func writeJSONError(w http.ResponseWriter, statusCode int, message string) {
	fmt.Println(message)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

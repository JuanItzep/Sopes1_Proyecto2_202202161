package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

type Message struct {
	Description string `json:"description"`
	Country     string `json:"country"`
	Weather     string `json:"weather"`
}

func send_message(ctx *fiber.Ctx) error {
	var msg Message
	if err := ctx.BodyParser(&msg); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request",
		})
	}

	var buf bytes.Buffer
	err := json.NewEncoder(&buf).Encode(msg)
	if err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Failed to write to buffer",
		})
	}

	req, err := http.Post("http://localhost:8080/message", "application/json", &buf)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to send message to gRPC client",
		})
	}

	if req.StatusCode != http.StatusOK {
		defer req.Body.Close()
		var respBody map[string]string
		if err := json.NewDecoder(req.Body).Decode(&respBody); err != nil {
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Error parsing error response from server",
			})
		}
		return ctx.Status(req.StatusCode).JSON(fiber.Map{
			"error": respBody["error"],
		})
	}

	fmt.Println("Received message:", req)
	return ctx.Status(fiber.StatusOK).JSON(fiber.Map{
		"status": "success",
	})
}

func main() {
	app := fiber.New()

	app.Post("/message", send_message)
	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("¡Hola, mundo!")
	})

	app.Listen(":3000")
}

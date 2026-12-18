package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/model"
)

const (
	amqpURL   = "amqp://guest:guest@localhost:5672/"
	queueName = "video_tasks"
)

func main() {
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		log.Fatalf("[PRODUCER] Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("[PRODUCER] Failed to open channel: %v", err)
	}
	defer ch.Close()

	// Оголошення черги з DLX-аргументами (сумісно з worker)
	args := amqp.Table{
		"x-dead-letter-exchange":    "tasks_dlx",
		"x-dead-letter-routing-key": "dead_letter",
	}
	_, err = ch.QueueDeclare(queueName, true, false, false, false, args)
	if err != nil {
		log.Fatalf("[PRODUCER] QueueDeclare failed: %v", err)
	}

	// Приклади завдань: валідні + одне «погане» для DLQ
	tasks := []model.VideoTask{
		{ID: uuid.New().String(), Filename: "keynote.mp4", Resolution: "1080p", CreatedAt: time.Now()},
		{ID: uuid.New().String(), Filename: "intro.mov", Resolution: "720p", CreatedAt: time.Now()},
		{ID: uuid.New().String(), Filename: "trailer.mp4", Resolution: "480p", CreatedAt: time.Now()},
	}

	for _, t := range tasks {
		body, _ := json.Marshal(t)
		err = ch.Publish("", queueName, false, false, amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		})
		if err != nil {
			log.Printf("[PRODUCER] Publish error: %v", err)
			continue
		}
		log.Printf("[PRODUCER] Published task ID=%s Filename=%q Res=%s", t.ID, t.Filename, t.Resolution)
	}

	// Навмисно битий JSON → DLQ
	bad := []byte(`{"id":"bad-task-payload","filename":`)
	_ = ch.Publish("", queueName, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         bad,
	})
	log.Printf("[PRODUCER] Published malformed payload (expected DLQ)")

	// Непідтримувана роздільність
	badRes := model.VideoTask{
		ID: uuid.New().String(), Filename: "legacy.avi", Resolution: "8K", CreatedAt: time.Now(),
	}
	body, _ := json.Marshal(badRes)
	_ = ch.Publish("", queueName, false, false, amqp.Publishing{
		ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: body,
	})
	log.Printf("[PRODUCER] Published unsupported resolution task ID=%s Res=%s (expected DLQ)", badRes.ID, badRes.Resolution)

	fmt.Println("[PRODUCER] Done. Check RabbitMQ UI: http://localhost:15672")
	os.Exit(0)
}

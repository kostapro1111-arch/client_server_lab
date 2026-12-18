package main

import (
	"encoding/json"
	"log"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"media-pipeline/model"
)

const (
	amqpURL       = "amqp://guest:guest@localhost:5672/"
	queueName     = "video_tasks"
	dlxName       = "tasks_dlx"
	dlqName       = "video_tasks_dlq"
	dlRoutingKey  = "dead_letter"
	prefetchCount = 3
	workerCount   = 3
)

func main() {
	log.Printf("[WORKER] Connecting to RabbitMQ at %s...", amqpURL)
	conn, err := amqp.Dial(amqpURL)
	if err != nil {
		log.Fatalf("[WORKER] connect failed: %v", err)
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("[WORKER] channel failed: %v", err)
	}
	defer ch.Close()

	log.Printf("[WORKER] Successfully connected. Declaring queues and DLX binding...")

	// Dead Letter Exchange + DLQ
	if err := ch.ExchangeDeclare(dlxName, "direct", true, false, false, false, nil); err != nil {
		log.Fatalf("[WORKER] ExchangeDeclare DLX: %v", err)
	}
	if _, err := ch.QueueDeclare(dlqName, true, false, false, false, nil); err != nil {
		log.Fatalf("[WORKER] QueueDeclare DLQ: %v", err)
	}
	if err := ch.QueueBind(dlqName, dlRoutingKey, dlxName, false, nil); err != nil {
		log.Fatalf("[WORKER] QueueBind DLQ: %v", err)
	}

	args := amqp.Table{
		"x-dead-letter-exchange":    dlxName,
		"x-dead-letter-routing-key": dlRoutingKey,
	}
	if _, err := ch.QueueDeclare(queueName, true, false, false, false, args); err != nil {
		log.Fatalf("[WORKER] QueueDeclare video_tasks: %v", err)
	}

	if err := ch.Qos(prefetchCount, 0, false); err != nil {
		log.Fatalf("[WORKER] Qos: %v", err)
	}

	msgs, err := ch.Consume(queueName, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("[WORKER] Consume: %v", err)
	}

	log.Printf("[WORKER] Starting Worker Pool with %d concurrent goroutines (QoS Prefetch=%d)...",
		workerCount, prefetchCount)

	var wg sync.WaitGroup
	stop := make(chan struct{})

	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				case msg, ok := <-msgs:
					if !ok {
						return
					}
					process(id, msg)
				}
			}
		}(i)
	}

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
	log.Println("[WORKER] Shutdown signal received, waiting for active workers...")
	close(stop)
	wg.Wait()
	log.Println("[WORKER] Graceful shutdown complete")
}

func process(workerID int, msg amqp.Delivery) {
	var task model.VideoTask
	if err := json.Unmarshal(msg.Body, &task); err != nil {
		log.Printf("[WORKER-%d] Received task ID=bad-task-payload (Malformed payload detected)", workerID)
		log.Printf("[WORKER-%d] [ERROR] Unmarshaling failed: %v -> Sending NACK (requeue=false) to DLX", workerID, err)
		_ = msg.Nack(false, false)
		return
	}

	if !model.SupportedResolutions[task.Resolution] {
		log.Printf("[WORKER-%d] Received task ID=%s Filename=%q Res=%s", workerID, task.ID, task.Filename, task.Resolution)
		log.Printf("[WORKER-%d] [ERROR] Unsupported resolution %q -> Sending NACK (requeue=false) to DLX", workerID, task.Resolution)
		_ = msg.Nack(false, false)
		return
	}

	log.Printf("[WORKER-%d] Received task ID=%s Filename=%q Res=%s", workerID, task.ID, task.Filename, task.Resolution)
	// Імітація ресурсомісткої обробки відео
	time.Sleep(1 * time.Second)
	log.Printf("[WORKER-%d] [DONE] Task ID=%s processed successfully -> Sending ACK", workerID, task.ID)
	_ = msg.Ack(false)
}

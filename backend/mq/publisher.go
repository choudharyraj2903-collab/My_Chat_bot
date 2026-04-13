package mq

import (
    "log"
    "strings"
    "backend/config"

    "github.com/streadway/amqp"
    "backend/email" // separate package for actual email sending
)

func RunPublisher() {
    rabbitURL := config.GetEnv("RABBITMQ_URL")
    if rabbitURL == "" {
        rabbitURL = "amqp://guest:guest@localhost:5672/"
    }

    conn, err := amqp.Dial(rabbitURL)
    if err != nil {
        log.Fatalf("Failed to connect to RabbitMQ: %v", err)
    }
    defer conn.Close()

    ch, err := conn.Channel()
    if err != nil {
        log.Fatalf("Failed to open channel: %v", err)
    }
    defer ch.Close()

    q, err := ch.QueueDeclare("email_queue", true, false, false, false, nil)
    if err != nil {
        log.Fatalf("Failed to declare queue: %v", err)
    }

    msgs, err := ch.Consume(q.Name, "", true, false, false, false, nil)
    if err != nil {
        log.Fatalf("Failed to register consumer: %v", err)
    }

    forever := make(chan bool)

    go func() {
        for d := range msgs {
            parts := strings.Split(string(d.Body), "|")
            if len(parts) != 2 {
                log.Println("Invalid message format")
                continue
            }
            to := parts[0]
            urlStr := parts[1]

            // If token in URL was escaped at publish time, ensure we pass the URL as-is
            // (consumer receives the full URL including token query param)
            // If additional escaping is needed, it should be handled when publishing.
            email.SendConfirmation(to, urlStr)
        }
    }()

    log.Println("Waiting for email messages...")
    <-forever
}
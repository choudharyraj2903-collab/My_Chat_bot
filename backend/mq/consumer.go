package mq

import (
    "fmt"
    "log"
    "net/url"
    "github.com/streadway/amqp"
    "backend/config"
)

func PublishEmailMessage(email, token string) error {
    rabbitURL := config.GetEnv("RABBITMQ_URL")
    if rabbitURL == "" {
        rabbitURL = "amqp://guest:guest@localhost:5672/"
    }

    conn, err := amqp.Dial(rabbitURL)
    if err != nil {
        return fmt.Errorf("failed to connect to RabbitMQ: %w", err)
    }
    defer conn.Close()

    ch, err := conn.Channel()
    if err != nil {
        return fmt.Errorf("failed to open channel: %w", err)
    }
    defer ch.Close()

    q, err := ch.QueueDeclare(
        "email_queue",
        true,
        false,
        false,
        false,
        nil,
    )
    if err != nil {
        return fmt.Errorf("failed to declare queue: %w", err)
    }

    frontend := config.GetEnv("FRONTEND_BASE_URL")
    if frontend == "" {
        frontend = "http://localhost:8080"
    }
    // URL-escape token to ensure safe query param transport
    esc := url.QueryEscape(token)
    body := fmt.Sprintf("%s|%s/confirm?token=%s", email, frontend, esc)
    err = ch.Publish(
        "",
        q.Name,
        false,
        false,
        amqp.Publishing{
            ContentType: "text/plain",
            Body:        []byte(body),
        },
    )
    if err != nil {
        return fmt.Errorf("failed to publish message: %w", err)
    }

    log.Printf("Queued email confirmation for %s", email)
    return nil
}
package broker

import (
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

type UserEvent struct {
	EventType string      `json:"event_type"`
	UserID    uuid.UUID   `json:"user_id"`
	Email     string      `json:"email"`
	Data      interface{} `json:"data,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

func NewRabbitMQ(url string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %w", err)
	}

	ch, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open a channel: %w", err)
	}

	err = ch.ExchangeDeclare(
		"user_events",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		ch.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare exchange: %w", err)
	}

	return &RabbitMQ{
		conn:    conn,
		channel: ch,
	}, nil
}

func (r *RabbitMQ) PublishUserEvent(event UserEvent) error {
	event.Timestamp = time.Now()

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	err = r.channel.Publish(
		"user_events",
		event.EventType,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
			Timestamp:   time.Now(),
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish event: %w", err)
	}

	log.Printf("Published event: %s for user: %s", event.EventType, event.UserID.String())
	return nil
}

func (r *RabbitMQ) PublishUserCreated(userID uuid.UUID, email string, data interface{}) error {
	return r.PublishUserEvent(UserEvent{
		EventType: "user.created",
		UserID:    userID,
		Email:     email,
		Data:      data,
	})
}

func (r *RabbitMQ) PublishUserUpdated(userID uuid.UUID, email string, data interface{}) error {
	return r.PublishUserEvent(UserEvent{
		EventType: "user.updated",
		UserID:    userID,
		Email:     email,
		Data:      data,
	})
}

func (r *RabbitMQ) PublishUserDeleted(userID uuid.UUID, email string) error {
	return r.PublishUserEvent(UserEvent{
		EventType: "user.deleted",
		UserID:    userID,
		Email:     email,
	})
}

func (r *RabbitMQ) Close() error {
	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			return err
		}
	}
	if r.conn != nil {
		if err := r.conn.Close(); err != nil {
			return err
		}
	}
	return nil
}

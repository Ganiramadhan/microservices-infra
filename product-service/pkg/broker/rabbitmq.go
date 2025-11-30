package broker

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/sirupsen/logrus"
)

type RabbitMQ struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

type ProductEvent struct {
	EventType   string      `json:"event_type"`
	ProductID   uuid.UUID   `json:"product_id"`
	ProductData interface{} `json:"product_data"`
	Timestamp   string      `json:"timestamp"`
}

func NewRabbitMQ(url string) (*RabbitMQ, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to RabbitMQ: %v", err)
	}

	channel, err := conn.Channel()
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to open channel: %v", err)
	}

	// Declare exchange
	err = channel.ExchangeDeclare(
		"products",
		"topic",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		channel.Close()
		conn.Close()
		return nil, fmt.Errorf("failed to declare exchange: %v", err)
	}

	return &RabbitMQ{
		conn:    conn,
		channel: channel,
	}, nil
}

func (r *RabbitMQ) PublishProductCreated(productData interface{}) error {
	return r.publishEvent("product.created", productData)
}

func (r *RabbitMQ) PublishProductUpdated(productData interface{}) error {
	return r.publishEvent("product.updated", productData)
}

func (r *RabbitMQ) PublishProductDeleted(productID uuid.UUID) error {
	return r.publishEvent("product.deleted", map[string]interface{}{
		"product_id": productID,
	})
}

func (r *RabbitMQ) publishEvent(routingKey string, data interface{}) error {
	body, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %v", err)
	}

	err = r.channel.Publish(
		"products",
		routingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		logrus.Errorf("Failed to publish event %s: %v", routingKey, err)
		return err
	}

	logrus.Infof("Published event: %s", routingKey)
	return nil
}

func (r *RabbitMQ) Close() {
	if r.channel != nil {
		r.channel.Close()
	}
	if r.conn != nil {
		r.conn.Close()
	}
}

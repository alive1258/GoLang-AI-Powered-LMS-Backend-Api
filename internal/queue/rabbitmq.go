package queue

import (
	"context"
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Client struct {
	conn    *amqp.Connection
	channel *amqp.Channel
}

func NewRabbitMQ(url string) (*Client, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}
	// Declare main exchange + DLX
	if err := ch.ExchangeDeclare("lms.events", "topic", true, false, false, false, nil); err != nil {
		return nil, err
	}
	if err := ch.ExchangeDeclare("lms.dlx", "topic", true, false, false, false, nil); err != nil {
		return nil, err
	}
	return &Client{conn: conn, channel: ch}, nil
}

func (c *Client) Publish(ctx context.Context, routingKey string, payload interface{}) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return c.channel.PublishWithContext(ctx,
		"lms.events", routingKey, false, false,
		amqp.Publishing{ContentType: "application/json", Body: body},
	)
}

func (c *Client) Consume(queueName, routingKey string) (<-chan amqp.Delivery, error) {
	// DLQ setup
	dlqName := queueName + ".dlq"
	_, _ = c.channel.QueueDeclare(dlqName, true, false, false, false, nil)
	_ = c.channel.QueueBind(dlqName, routingKey, "lms.dlx", false, nil)

	q, err := c.channel.QueueDeclare(queueName, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    "lms.dlx",
		"x-dead-letter-routing-key": routingKey,
	})
	if err != nil {
		return nil, err
	}
	if err := c.channel.QueueBind(q.Name, routingKey, "lms.events", false, nil); err != nil {
		return nil, err
	}
	return c.channel.Consume(q.Name, "", false, false, false, false, nil)
}

func (c *Client) Close() {
	_ = c.channel.Close()
	_ = c.conn.Close()
}

func MustLog(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %v", msg, err)
	}
}
package message

import (
	"encoding/json"
	"log"
	"user-service/config"

	"github.com/streadway/amqp"
)

func PublishMessage(email, message, notif_type string) error {
	// Implement RabbitMQ message publishing logic here
	conn, err := config.NewConfig().NewRabbitMQ()
	if err != nil {
		log.Printf("PublishMessage: failed to connect to RabbitMQ: %v", err)
		return err
	}

	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("PublishMessage: failed to open a channel: %v", err)
		return err
	}

	defer ch.Close()
	// Declare a queue for the messages
	queue, err := ch.QueueDeclare(
		notif_type, // name
		true,       // durable
		false,      // delete when unused
		false,      // exclusive
		false,      // no-wait
		nil,        // arguments
	)

	if err != nil {
		log.Printf("PublishMessage: failed to declare a queue: %v", err)
		return err
	}

	notification := map[string]string{
		"email":   email,
		"message": message,
	}

	body, err := json.Marshal(notification)
	if err != nil {
		log.Printf("PublishMessage: failed to marshal message body: %v", err)
		return err
	}

	return ch.Publish(
		"",         // exchange
		queue.Name, // routing key
		false,      // mandatory
		false,      // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
}

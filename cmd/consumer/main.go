package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"github.com/IBM/sarama"
	"github.com/redis/go-redis/v9"
)

type handler struct{}

func main() {
	// init redis client
	rdb := New(redis.NewClient(&redis.Options{Addr: "localhost:6379"}))

	// Init the consumer group
	broker := []string{"localhost:9092"}
	consumerGroupName := "demo-consumer"
	consumerGroup, err := sarama.NewConsumerGroup(broker, consumerGroupName, sarama.NewConfig())
	if err != nil {
		slog.Error("Error creating consumer group", "error", err)
		os.Exit(1)
	}
	// Config the handler
	topics := []string{"test-topic"}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	// First signal to the broker that the consumer group is shutting down, then stop
	defer stop()
	defer consumerGroup.Close()
	for {
		if err := consumerGroup.Consume(ctx, topics, handler{}); err != nil {
			slog.Error("Error from consumer group", "error", err)
		}
		if ctx.Err() != nil {
			slog.Info("Shutting down", "reason", ctx.Err().Error())
			break
		}
	}
}

func (h handler) Setup(cgs sarama.ConsumerGroupSession) error {
	slog.Info("Setup has been called!")
	return nil
}
func (h handler) Cleanup(cgs sarama.ConsumerGroupSession) error {
	slog.Info("Cleanup has been called!")
	return nil
}
func (h handler) ConsumeClaim(cgs sarama.ConsumerGroupSession, cgc sarama.ConsumerGroupClaim) error {
	slog.Info("Consuming!", "partition", cgc.Partition())
	// Load a handler

	for message := range cgc.Messages() {
		// Invoke the handler here with message.Value
		if err := ; err != nil {
			return err
		}
		// Commit the offset
		cgs.MarkMessage(message, "")
	}
	return nil
}

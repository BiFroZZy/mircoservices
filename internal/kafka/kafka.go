package kafka

import (
	"context"
	"time"
	"microservices/internal/logger"

	"github.com/segmentio/kafka-go"
)

func SendMessageKafka(ctx context.Context, value string) error{
	logger := logger.Logger()
	writer := kafka.NewWriter(kafka.WriterConfig{
		Brokers:[]string{"localhost:9092"},
		Topic: "topic",
		MaxAttempts: 10,
		Balancer: &kafka.RoundRobin{},
		BatchSize:    100, 
		RequiredAcks: -1,
		BatchTimeout: 10 * time.Millisecond,
	})
	defer writer.Close()

	msg := kafka.Message{
		Value: []byte(value),
	}
	if err := writer.WriteMessages(ctx, msg); err != nil{
		logger.Err(err).Msg("Error occured while sending message kafka")
		return err
	}
	return nil
}

func ReadMessageKafka(ctx context.Context) (kafka.Message, error){
	var emptyMessage kafka.Message
	logger := logger.Logger()
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{"localhost:9092"},
		Topic: "topic",  
		GroupID: "group",
		StartOffset: kafka.FirstOffset,
	})
	defer reader.Close()

	msg, err := reader.FetchMessage(ctx)
	if err != nil{
		logger.Err(err).Msg("Error occured while reading message kafka")
		return emptyMessage,err
	}
	if err := reader.CommitMessages(ctx, msg); err !=nil{
		logger.Err(err).Msg("Error occured while commiting message kafka")
		return msg, err
	}
	return msg, err
}
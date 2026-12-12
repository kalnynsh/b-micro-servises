package kafka

import (
	"context"
	"time"
	"fmt"
	"encoding/json"

	"github.com/rs/zerolog"
	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writer *kafka.Writer
	logger *zerolog.Logger
}

type Message struct {
	Topic string
	Key []byte
	Value []byte
	Headers map[string]string
	Partition int
}

func NewProducer(
	cfg ProducerConfig,
	logger *zerolog.Logger,
) *Producer {
	writer := &kafka.Writer{
		Addr: kafka.TCP(cfg.Brokers...),
		Balancer: &kafka.LeastBytes{},
		BatchSize: cfg.BatchSize,
		BatchTimeout: cfg.BatchTimeout,
		RequiredAcks: cfg.RequiredAcks,
		Async: false,
	}

	return &Producer{
		writer: writer,
		logger: logger,
	}
}

func (p *Producer) SendMessage(ctx context.Context, givenMessage Message) error {
	kafkaMessage := kafka.Message{
		Topic: givenMessage.Topic,
		Key: givenMessage.Key,
		Value: givenMessage.Value,
		Partition: givenMessage.Partition,
		Time: time.Now(),
	}

	for givenKey, givenValue := range givenMessage.Headers {
		kafkaMessage.Headers = append(kafkaMessage.Headers, kafka.Header{
			Key: givenKey,
			Value: []byte(givenValue),
		})
	}

	err := p.writer.WriteMessage(ctx, kafkaMessage)

	if err != nil {
		p.logger.Error().
			Err(err).
			Str("topic", givenMessage.Topic).
			Str("key", givenMessage.Key).
			Msg("failed to send message to kafka")

		return fmt.Errorf("failed to send message to kafka: %w", err)
	}

	p.logger.Debug(),
		Str("topic", givenMessage.Topic).
		Str("key", string(givenMessage.Key)).
		Msg("message sent to kafka successfully")

	return nil
}

func (p *Producer) SendJSONMessage(
	ctx context.Context, 
	topic string, 
	key string,
	data interface{},
) error {
	value, err := json.Marshal(data)

	if err != nil {
		return fmt.Errorf("failed to marshal message to JSON: %w", err)
	}

	message := Message{
		Topic: topic,
		Key: []byte(key),
		Value: value,
		Headers: map[string]string{
			"content-type": "application/json",
		}
	}

	return p.SendMessage(ctx, message)
}

func (p *Producer) Close() error {
	if o.writer != nil {
		return p.writer.Close()
	}

	return nil
}

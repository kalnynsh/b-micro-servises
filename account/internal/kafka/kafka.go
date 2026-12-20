package kafka

import (
	"account/internal/kafka"
	"context"
	"fmt"

	"github.com/rs/zerolog"
	kafka "github.com/segmentio/kafka-go"
)

type Client interface {
	Publish(
		ctx context.Context,
		topic string,
		key string,
		data interface{},
	) error

	Subscribe(
		ctx context.Context,
		topic string,
		handler MessageHandler,
	) error

	Close() error
}

type MessageHandler func(
	ctx context.Context,
	topic string,
	key string,
	data []byte,
) error

type Kafka struct {
	producer *Producer
	brokers  []string
	groupID  string
	logger   *zerolog.Logger
}

func New(
	producer *Producer,
	brokers []string,
	groupID string,
	logger *zerolog.Logger,
) *Kafka {
	return &Kafka{
		producer: producer,
		brokers:  brokers,
		groupID:  groupID,
		logger:   logger,
	}
}

func (k *Kafka) Publish(
	ctx context.Context,
	topic string,
	key string,
	data interface{},
) error {
	return k.producer.SendJSONMessage(
		ctx,
		topic,
		key,
		data,
	)
}

func (k *Kafka) Subscribe(
	ctx context.Context,
	topic string,
	handler MessageHandler,
) error {
	uniqueGroupID := k.groupID + "_" + topic

	cfg := DefaultConsumerConfig(
		k.brokers,
		uniqueGroupID,
		[]string{topic},
	)

	consumer := NewConsumer(cfg, k.logger)

	go func() {
		k.logger.Info().
			Str("topic", topic).
			Str("group_id", uniqueGroupID).
			Msg("subscribing to topic")

		messageHandler := ConsumerMessageHandler(
			func(ctx context.Context, msg kafka.Message) error {
				return handler(
					ctx,
					msg.Topic,
					string(msg.Key),
					msg.Value,
				)
			},
		)

		consumer.Start(ctx, messageHandler)
	}()

	return nil
}

func (k *Kafka) Close() error {
	if k.producer != nil {
		if err := k.producer.Close(); err != nil {
			return fmt.Errorf("failed to close producer: %w", err)
		}
	}

	return nil
}

package rabbitmq

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"broker-lab/cmd/broker-lab/model"
	labruntime "broker-lab/cmd/broker-lab/runtime"

	"github.com/IBM/sarama"
	"github.com/ThreeDotsLabs/watermill"
	watermillamqp "github.com/ThreeDotsLabs/watermill-amqp/v3/pkg/amqp"
	watermillkafka "github.com/ThreeDotsLabs/watermill-kafka/v3/pkg/kafka"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/urfave/cli/v3"
)

const (
	topicSMSCommandsProcessed = "sms.commands.processed"
	topicSMSProviderEvents    = "sms.provider.events"
)

func SMSBackendCommand(version string) *cli.Command {
	return &cli.Command{
		Name:  "sms-backend",
		Usage: "consume SendSMSCommand traffic from RabbitMQ and process SMS work",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:     "rabbit-url",
				Usage:    "RabbitMQ AMQP endpoint",
				Sources:  cli.EnvVars("RABBITMQ_URL"),
				Required: true,
			},
			&cli.StringFlag{
				Name:  "rabbit-exchange",
				Usage: "RabbitMQ exchange for SendSMSCommand messages",
				Value: "sms.commands",
			},
			&cli.IntFlag{
				Name:  "rabbit-prefetch",
				Usage: "RabbitMQ consumer prefetch count",
				Value: 10,
			},
			&cli.StringFlag{
				Name:     "kafka-brokers",
				Usage:    "comma-separated Kafka broker addresses",
				Sources:  cli.EnvVars("KAFKA_BROKERS"),
				Required: true,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			cfg := labruntime.ConfigFromCommand(cmd, "sms-backend", version)
			sb := smsBackend{
				rabbitUrl:         cmd.String("rabbit-url"),
				exchange:          cmd.String("rabbit-exchange"),
				prefetch:          cmd.Int("rabbit-prefetch"),
				kafkaBrokers:      cmd.String("kafka-brokers"),
				providerSimulator: labruntime.DefaultProviderSimulatorConfig(),
				logger:            labruntime.NewLogger(cfg.LogFormat),
			}
			go func() {
				if err := sb.start(ctx); err != nil {
					sb.logger.Error("sms backend failed", "error", err)
					panic(err)
				}
			}()
			return labruntime.Run(ctx, cfg)
		},
	}
}

type smsBackend struct {
	rabbitUrl         string
	exchange          string
	prefetch          int
	kafkaBrokers      string
	providerSimulator labruntime.ProviderSimulatorConfig
	logger            *slog.Logger
}

func (sb *smsBackend) start(ctx context.Context) error {
	kafkaPublisher, err := watermillkafka.NewPublisher(
		watermillkafka.PublisherConfig{
			Brokers:               strings.Split(sb.kafkaBrokers, ","),
			Marshaler:             watermillkafka.DefaultMarshaler{},
			OverwriteSaramaConfig: newKafkaSaramaConfig(),
		},
		watermill.NewSlogLogger(sb.logger),
	)
	if err != nil {
		return fmt.Errorf("create Kafka Watermill publisher: %w", err)
	}
	defer kafkaPublisher.Close()

	watermillConfig := newBaseWatermillConfig(sb.rabbitUrl, sb.exchange)
	watermillConfig.Consume.Qos.PrefetchCount = sb.prefetch

	subscriber, err := watermillamqp.NewSubscriber(watermillConfig, watermill.NewSlogLogger(sb.logger))
	if err != nil {
		return fmt.Errorf("create RabbitMQ Watermill subscriber: %w", err)
	}
	defer subscriber.Close()

	messages, err := subscriber.Subscribe(ctx, sb.exchange)
	if err != nil {
		return fmt.Errorf("subscribe to RabbitMQ SendSMSCommand queue: %w", err)
	}

	sb.logger.Info("started SMSBackend",
		"rabbitmq_exchange", sb.exchange,
		"rabbitmq_prefetch", sb.prefetch,
		"kafka_brokers", sb.kafkaBrokers,
	)

	sb.consumeSMSCommands(ctx, messages, kafkaPublisher)
	return nil
}

// newKafkaSaramaConfig returns a sarama config for connecting to Redpanda's
// internal TLS listener. The operator provisions self-signed certificates so
// we skip verification in this lab environment.
func newKafkaSaramaConfig() *sarama.Config {
	cfg := sarama.NewConfig()
	cfg.Producer.Return.Successes = true
	cfg.Net.TLS.Enable = true
	cfg.Net.TLS.Config = &tls.Config{InsecureSkipVerify: true} //nolint:gosec // lab-only
	return cfg
}

func (sb *smsBackend) consumeSMSCommands(
	ctx context.Context,
	messages <-chan *message.Message,
	kafkaPublisher *watermillkafka.Publisher,
) {
	for msg := range messages {
		var command model.SendSMSCommand
		if err := json.Unmarshal(msg.Payload, &command); err != nil {
			sb.logger.Error("failed to decode SendSMSCommand", "message_uuid", msg.UUID, "error", err)
			msg.Nack()
			continue
		}

		sb.handleCommand(ctx, &command, msg, kafkaPublisher)
	}
}

func (sb *smsBackend) handleCommand(
	_ context.Context,
	command *model.SendSMSCommand,
	msg *message.Message,
	kafkaPublisher *watermillkafka.Publisher,
) {
	now := time.Now()

	outcome, duration := sb.providerSimulator.SimulateProviderRPC()
	time.Sleep(duration)

	processedAt := time.Now()
	providerID := "synthetic"
	providerMsgID := fmt.Sprintf("provider_%s_%d", command.Id, now.UnixNano())

	processedEvent := model.SMSCommandProcessedEvent{
		CommandId:          command.Id,
		TenantId:           command.TenantId,
		ProviderId:         providerID,
		ProviderMessageID:  providerMsgID,
		ProviderDurationMS: duration.Milliseconds(),
		ProviderOutcome:    outcome,
		RequestedAt:        command.RequestedAt,
		ProcessedAt:        processedAt,
	}

	providerEvent := model.SMSProviderEvent{
		CommandId:          command.Id,
		ProviderId:         providerID,
		ProviderMessageId:  providerMsgID,
		ProviderDurationMS: duration.Milliseconds(),
		ProviderOutcome:    outcome,
	}

	if outcome != model.OutcomeAccepted {
		providerEvent.Message = fmt.Sprintf("provider returned %s after %v", outcome, duration)
	}

	sb.publishKafkaEvents(kafkaPublisher, command.TenantId, &processedEvent, &providerEvent)

	msg.Ack()

	sb.logger.Info("processed command",
		"command_id", command.Id,
		"tenant_id", command.TenantId,
		"outcome", outcome,
		"duration_ms", duration.Milliseconds(),
	)
}

func (sb *smsBackend) publishKafkaEvents(
	publisher *watermillkafka.Publisher,
	tenantID string,
	processedEvent *model.SMSCommandProcessedEvent,
	providerEvent *model.SMSProviderEvent,
) {
	processedPayload, err := json.Marshal(processedEvent)
	if err != nil {
		sb.logger.Error("failed to marshal SMSCommandProcessedEvent", "error", err)
	} else {
		processedMsg := message.NewMessage(watermill.NewUUID(), processedPayload)
		processedMsg.Metadata.Set("content_type", "application/json")
		processedMsg.Metadata.Set("message_type", "SMSCommandProcessedEvent")
		processedMsg.Metadata.Set("tenant_id", tenantID)
		if err := publisher.Publish(topicSMSCommandsProcessed, processedMsg); err != nil {
			sb.logger.Error("failed to publish SMSCommandProcessedEvent", "error", err)
		}
	}

	providerPayload, err := json.Marshal(providerEvent)
	if err != nil {
		sb.logger.Error("failed to marshal SMSProviderEvent", "error", err)
	} else {
		providerMsg := message.NewMessage(watermill.NewUUID(), providerPayload)
		providerMsg.Metadata.Set("content_type", "application/json")
		providerMsg.Metadata.Set("message_type", "SMSProviderEvent")
		providerMsg.Metadata.Set("tenant_id", tenantID)
		if err := publisher.Publish(topicSMSProviderEvents, providerMsg); err != nil {
			sb.logger.Error("failed to publish SMSProviderEvent", "error", err)
		}
	}
}

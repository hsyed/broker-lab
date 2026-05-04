package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"broker-lab/cmd/broker-lab/model"
	labruntime "broker-lab/cmd/broker-lab/runtime"

	"github.com/ThreeDotsLabs/watermill"
	watermillamqp "github.com/ThreeDotsLabs/watermill-amqp/v3/pkg/amqp"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/urfave/cli/v3"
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
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			cfg := labruntime.ConfigFromCommand(cmd, "sms-backend", version)
			sb := smsBackend{
				rabbitUrl:         cmd.String("rabbit-url"),
				exchange:          cmd.String("rabbit-exchange"),
				prefetch:          cmd.Int("rabbit-prefetch"),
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
	providerSimulator labruntime.ProviderSimulatorConfig
	logger            *slog.Logger
}

func (sb *smsBackend) start(ctx context.Context) error {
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

	sb.logger.Info("started SMSBackend RabbitMQ subscriber",
		"exchange", sb.exchange,
		"prefetch", sb.prefetch,
	)

	sb.consumeSMSCommands(ctx, messages)
	return nil
}

func (sb *smsBackend) consumeSMSCommands(ctx context.Context, messages <-chan *message.Message) {
	for msg := range messages {
		var command model.SendSMSCommand
		if err := json.Unmarshal(msg.Payload, &command); err != nil {
			sb.logger.Error("failed to decode SendSMSCommand", "message_uuid", msg.UUID, "error", err)
			msg.Nack()
			continue
		}

		sb.handleCommand(ctx, &command, msg)
	}
}

func (sb *smsBackend) handleCommand(_ context.Context, command *model.SendSMSCommand, msg *message.Message) {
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

	// TODO: publish processedEvent to Redpanda topic sms.commands.processed
	// TODO: publish providerEvent to Redpanda topic sms.provider.events

	_ = processedEvent
	_ = providerEvent

	msg.Ack()

	sb.logger.Info("processed command",
		"command_id", command.Id,
		"tenant_id", command.TenantId,
		"outcome", outcome,
		"duration_ms", duration.Milliseconds(),
	)
}

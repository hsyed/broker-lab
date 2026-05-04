package rabbitmq

// import (
// 	"context"
// 	"encoding/json"
// 	"fmt"
// 	"log/slog"

// 	"broker-lab/cmd/broker-lab/model"
// 	labruntime "broker-lab/cmd/broker-lab/runtime"

// 	"github.com/ThreeDotsLabs/watermill"
// 	watermillamqp "github.com/ThreeDotsLabs/watermill-amqp/v3/pkg/amqp"
// 	"github.com/ThreeDotsLabs/watermill/message"
// 	"github.com/urfave/cli/v3"
// )

// type smsBackendConfig struct {
// 	rabbitURL string
// 	exchange  string
// 	queue     string
// 	dlx       string
// 	dlqKey    string
// 	prefetch  int
// }

// func SMSBackendCommand(version string) *cli.Command {
// 	return &cli.Command{
// 		Name:  "sms-backend",
// 		Usage: "consume SendSMSCommand traffic from RabbitMQ and process SMS work",
// 		Flags: []cli.Flag{
// 			&cli.StringFlag{
// 				Name:    "rabbit-url",
// 				Usage:   "RabbitMQ AMQP endpoint",
// 				Sources: cli.EnvVars("RABBITMQ_URL"),
// 			},
// 			&cli.StringFlag{
// 				Name:  "rabbit-exchange",
// 				Usage: "RabbitMQ exchange for SendSMSCommand messages",
// 				Value: "sms.commands",
// 			},
// 			&cli.StringFlag{
// 				Name:  "rabbit-queue",
// 				Usage: "RabbitMQ queue bound to the SendSMSCommand exchange",
// 				Value: "sms.commands.send",
// 			},
// 			&cli.StringFlag{
// 				Name:  "rabbit-dlx",
// 				Usage: "RabbitMQ dead-letter exchange for rejected SendSMSCommand messages",
// 				Value: "sms.commands.dlx",
// 			},
// 			&cli.StringFlag{
// 				Name:  "rabbit-dlq-key",
// 				Usage: "RabbitMQ dead-letter routing key",
// 				Value: "dead",
// 			},
// 			&cli.IntFlag{
// 				Name:  "rabbit-prefetch",
// 				Usage: "RabbitMQ consumer prefetch count",
// 				Value: 10,
// 			},
// 		},
// 		Action: func(ctx context.Context, cmd *cli.Command) error {
// 			cfg := labruntime.ConfigFromCommand(cmd, "sms-backend", version)
// 			logger := labruntime.NewLogger(cfg.LogFormat)
// 			backendCfg, err := smsBackendConfigFromCommand(cmd)
// 			if err != nil {
// 				return err
// 			}
// 			subscriber, err := startSMSBackend(ctx, logger, backendCfg)
// 			if err != nil {
// 				return err
// 			}
// 			defer subscriber.Close()

// 			return labruntime.Run(ctx, cfg)
// 		},
// 	}
// }

// func smsBackendConfigFromCommand(cmd *cli.Command) (smsBackendConfig, error) {
// 	rabbitURL := cmd.String("rabbit-url")

// 	return smsBackendConfig{
// 		rabbitURL: rabbitURL,
// 		exchange:  cmd.String("rabbit-exchange"),
// 		queue:     cmd.String("rabbit-queue"),
// 		dlx:       cmd.String("rabbit-dlx"),
// 		dlqKey:    cmd.String("rabbit-dlq-key"),
// 		prefetch:  cmd.Int("rabbit-prefetch"),
// 	}, nil
// }

// func startSMSBackend(ctx context.Context, logger *slog.Logger, cfg smsBackendConfig) (message.Subscriber, error) {
// 	if cfg.exchange == "" || cfg.queue == "" || cfg.dlx == "" || cfg.dlqKey == "" {
// 		return nil, fmt.Errorf("rabbit exchange, queue, dlx, and dlq key must be set")
// 	}

// 	amqpCfg := amqpConfig{
// 		rabbitURL: cfg.rabbitURL,
// 		exchange:  cfg.exchange,
// 		queue:     cfg.queue,
// 		dlx:       cfg.dlx,
// 		dlqKey:    cfg.dlqKey,
// 		prefetch:  cfg.prefetch,
// 	}
// 	subscriber, err := watermillamqp.NewSubscriber(amqpCfg.watermillConfig(), watermill.NewSlogLogger(logger))
// 	if err != nil {
// 		return nil, fmt.Errorf("create RabbitMQ Watermill subscriber: %w", err)
// 	}

// 	messages, err := subscriber.Subscribe(ctx, cfg.exchange)
// 	if err != nil {
// 		subscriber.Close()
// 		return nil, fmt.Errorf("subscribe to RabbitMQ SendSMSCommand queue: %w", err)
// 	}

// 	go consumeSMSCommands(logger, messages)
// 	logger.Info("started SMSBackend RabbitMQ subscriber",
// 		"exchange", cfg.exchange,
// 		"queue", cfg.queue,
// 		"prefetch", cfg.prefetch,
// 	)
// 	return subscriber, nil
// }

// func consumeSMSCommands(logger *slog.Logger, messages <-chan *message.Message) {
// 	for msg := range messages {
// 		var command model.SendSMSCommand
// 		if err := json.Unmarshal(msg.Payload, &command); err != nil {
// 			logger.Error("failed to decode SendSMSCommand", "message_uuid", msg.UUID, "error", err)
// 			msg.Nack()
// 			continue
// 		}

// 		logger.Info("received SendSMSCommand",
// 			"message_uuid", msg.UUID,
// 			"command_id", command.Id,
// 			"tenant_id", command.TenantId,
// 		)
// 		msg.Ack()
// 	}
// }

package rabbitmq

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"sync"
	"time"

	"broker-lab/cmd/broker-lab/model"
	labruntime "broker-lab/cmd/broker-lab/runtime"

	"github.com/ThreeDotsLabs/watermill"
	watermillamqp "github.com/ThreeDotsLabs/watermill-amqp/v3/pkg/amqp"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/urfave/cli/v3"
	"golang.org/x/time/rate"
)

func TrafficGeneratorCommand(version string) *cli.Command {
	return &cli.Command{
		Name:  "traffic-generator",
		Usage: "publish synthetic SendSMSCommand traffic to RabbitMQ",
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
				Name:  "loops",
				Usage: "number of concurrent traffic generator loops",
				Value: 1,
			},
			&cli.IntFlag{
				Name:  "tokens-per-minute",
				Usage: "target SendSMSCommand rate per loop (token bucket refill rate)",
				Value: 60,
			},
			&cli.IntFlag{
				Name:  "tenant-count",
				Usage: "number of synthetic tenants to spread traffic across",
				Value: 10,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			cfg := labruntime.ConfigFromCommand(cmd, "traffic-generator", version)
			tg := trafficGenerator{
				rabbitUrl:       cmd.String("rabbit-url"),
				exchange:        cmd.String("rabbit-exchange"),
				tokensPerMinute: cmd.Int("tokens-per-minute"),
				tenantCount:     cmd.Int("tenant-count"),
				loops:           cmd.Int("loops"),
				logger:          labruntime.NewLogger(cfg.LogFormat),
			}
			go func() {
				if err := tg.start(ctx); err != nil {
					tg.logger.Error("traffic generator failed", "error", err)
					panic(err)
				}
			}()
			return labruntime.Run(ctx, cfg)
		},
	}
}

type trafficGenerator struct {
	rabbitUrl       string
	exchange        string
	tokensPerMinute int
	tenantCount     int
	loops           int
	logger          *slog.Logger
}

func (tg *trafficGenerator) start(ctx context.Context) error {
	watermillConfig := newBaseWatermillConfig(tg.rabbitUrl, tg.exchange)
	watermillConfig.Publish.ChannelPoolSize = tg.tenantCount
	publisher, err := watermillamqp.NewPublisher(watermillConfig, watermill.NewSlogLogger(tg.logger))
	if err != nil {
		return fmt.Errorf("create RabbitMQ Watermill publisher: %w", err)
	}
	defer publisher.Close()

	tg.logger.Info("starting traffic generator",
		"exchange", tg.exchange,
		"loops", tg.loops,
		"tokens_per_minute", tg.tokensPerMinute,
		"tenant_count", tg.tenantCount,
	)

	// TODO this needs proper supervision
	var wg sync.WaitGroup
	for i := range tg.loops {
		wg.Add(1)
		go func(loopID int) {
			defer wg.Done()
			tg.runGeneratorLoop(ctx, publisher, loopID)
		}(i)
	}

	wg.Wait()
	return nil
}

func (tg *trafficGenerator) runGeneratorLoop(
	ctx context.Context,
	publisher *watermillamqp.Publisher,
	loopID int,
) {
	// Token bucket: refill at tokensPerMinute/60 tokens per second, bucket
	// capacity is one minute's worth. The bucket starts full by default.
	refillRate := rate.Limit(tg.tokensPerMinute) / 60.0
	burst := tg.tokensPerMinute
	limiter := rate.NewLimiter(refillRate, burst)

	// Drain the full initial bucket so the loop begins at the sustained rate
	// immediately rather than firing a burst of tokensPerMinute messages on startup.
	if err := limiter.WaitN(ctx, burst); err != nil {
		return
	}

	rng := rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), uint64(loopID)))

	for {
		if err := limiter.Wait(ctx); err != nil {
			return
		}

		tenantIdx := rng.IntN(tg.tenantCount)
		command := model.SendSMSCommand{
			Id:          "cmd_" + watermill.NewShortUUID(),
			TenantId:    fmt.Sprintf("tenant_%04d", tenantIdx+1),
			Recipient:   fmt.Sprintf("+1555%07d", rng.IntN(10000000)),
			Sender:      "BROKERLAB",
			Body:        "synthetic sms command",
			RequestedAt: time.Now().UTC(),
		}

		publishCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		msg, err := newSendSMSCommandMessage(publishCtx, command)
		if err != nil {
			tg.logger.Error("failed to build SendSMSCommand message", "error", err, "loop", loopID)
			cancel()
			continue
		}

		if err := publisher.Publish(tg.exchange, msg); err != nil {
			tg.logger.Error("failed to publish SendSMSCommand", "error", err, "loop", loopID)
			cancel()
			continue
		}
		cancel()

		tg.logger.Debug("published SendSMSCommand",
			"loop", loopID,
			"message_uuid", msg.UUID,
			"tenant_id", command.TenantId,
		)
	}
}

func newSendSMSCommandMessage(ctx context.Context, command model.SendSMSCommand) (*message.Message, error) {
	payload, err := json.Marshal(command)
	if err != nil {
		return nil, err
	}

	msg := message.NewMessageWithContext(ctx, command.Id, payload)
	// Watermill's DefaultMarshaler forwards all metadata as AMQP headers (not
	// standard AMQP properties). content_type and message_type let consumers
	// identify and decode the payload without inspecting the body; tenant_id
	// enables per-tenant filtering at the consumer side.
	msg.Metadata.Set("content_type", "application/json")
	msg.Metadata.Set("message_type", "SendSMSCommand")
	msg.Metadata.Set("tenant_id", command.TenantId)
	return msg, nil
}

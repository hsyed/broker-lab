package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"broker-lab/cmd/broker-lab/rabbitmq"
	"broker-lab/cmd/broker-lab/redpanda"

	"github.com/urfave/cli/v3"
)

const version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cmd := &cli.Command{
		Name:    "broker-lab",
		Usage:   "run the SMS broker learning lab actors",
		Version: version,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:  "metrics-addr",
				Usage: "address for /healthz and /metrics",
				Value: ":9090",
			},
			&cli.StringFlag{
				Name:  "log-format",
				Usage: "log format: json or text",
				Value: "json",
				Validator: func(value string) error {
					switch value {
					case "json", "text":
						return nil
					default:
						return fmt.Errorf("unsupported log format %q: expected json or text", value)
					}
				},
			},
		},
		Commands: []*cli.Command{
			rabbitmq.TrafficGeneratorCommand(version),
			// rabbitmq.SMSBackendCommand(version),
			redpanda.BillingProcessorCommand(version),
			redpanda.SLAProcessorCommand(version),
		},
		Suggest: true,
	}

	if err := cmd.Run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

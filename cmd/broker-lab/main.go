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
		Commands: []*cli.Command{
			rabbitmq.TrafficGeneratorCommand(runtimeFlags, trafficGenerator),
			rabbitmq.SMSBackendCommand(runtimeFlags, smsBackend),
			redpanda.BillingProcessorCommand(runtimeFlags, billingProcessor),
			redpanda.SLAProcessorCommand(runtimeFlags, slaProcessor),
		},
		Suggest: true,
	}

	if err := cmd.Run(ctx, os.Args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

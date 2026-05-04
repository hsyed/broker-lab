package redpanda

import (
	"context"

	labruntime "broker-lab/cmd/broker-lab/runtime"

	"github.com/urfave/cli/v3"
)

func BillingProcessorCommand(version string) *cli.Command {
	return &cli.Command{
		Name:  "billing-processor",
		Usage: "consume SMSCommandProcessedEvent records from Redpanda for billing",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return labruntime.Run(ctx, labruntime.ConfigFromCommand(cmd, "billing-processor", version))
		},
	}
}

func SLAProcessorCommand(version string) *cli.Command {
	return &cli.Command{
		Name:  "sla-processor",
		Usage: "consume SMSProviderEvent records from Redpanda for SLA analysis",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return labruntime.Run(ctx, labruntime.ConfigFromCommand(cmd, "sla-processor", version))
		},
	}
}

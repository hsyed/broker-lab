package redpanda

import "github.com/urfave/cli/v3"

type flagSet func() []cli.Flag

func BillingProcessorCommand(flags flagSet, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "billing-processor",
		Usage:  "consume SMSCommandProcessedEvent records from Redpanda for billing",
		Flags:  flags(),
		Action: action,
	}
}

func SLAProcessorCommand(flags flagSet, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "sla-processor",
		Usage:  "consume SMSProviderEvent records from Redpanda for SLA analysis",
		Flags:  flags(),
		Action: action,
	}
}

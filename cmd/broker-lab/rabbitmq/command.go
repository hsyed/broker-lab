package rabbitmq

import "github.com/urfave/cli/v3"

type flagSet func() []cli.Flag

func TrafficGeneratorCommand(flags flagSet, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "traffic-generator",
		Usage:  "publish synthetic SendSMSCommand traffic to RabbitMQ",
		Flags:  flags(),
		Action: action,
	}
}

func SMSBackendCommand(flags flagSet, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "sms-backend",
		Usage:  "consume SendSMSCommand traffic from RabbitMQ and process SMS work",
		Flags:  flags(),
		Action: action,
	}
}

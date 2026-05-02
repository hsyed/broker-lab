package rabbitmq

import "github.com/urfave/cli/v3"

type flagSet func() []cli.Flag

func Command(flags flagSet, producer cli.ActionFunc, consumer cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:  "rabbitmq",
		Usage: "run RabbitMQ producer and consumer stubs",
		Commands: []*cli.Command{
			producerCommand(flags, producer),
			consumerCommand(flags, consumer),
		},
	}
}

func producerCommand(flags flagSet, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "producer",
		Usage:  "run the RabbitMQ producer stub",
		Flags:  flags(),
		Action: action,
	}
}

func consumerCommand(flags flagSet, action cli.ActionFunc) *cli.Command {
	return &cli.Command{
		Name:   "consumer",
		Usage:  "run the RabbitMQ consumer stub",
		Flags:  flags(),
		Action: action,
	}
}

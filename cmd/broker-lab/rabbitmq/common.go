package rabbitmq

import (
	"github.com/ThreeDotsLabs/watermill"
	watermillamqp "github.com/ThreeDotsLabs/watermill-amqp/v3/pkg/amqp"
	amqp091 "github.com/rabbitmq/amqp091-go"
)

func newBaseWatermillConfig(rabbitURL, exchange string) watermillamqp.Config {
	cfg := watermillamqp.NewDurablePubSubConfig(
		rabbitURL,
		watermillamqp.GenerateQueueNameTopicName,
	)
	cfg.TopologyBuilder = noopTopologyBuilder{}
	cfg.Marshaler = watermillamqp.DefaultMarshaler{
		PostprocessPublishing: func(publishing amqp091.Publishing) amqp091.Publishing {
			publishing.ContentType = "application/json"
			return publishing
		},
	}

	cfg.Exchange.GenerateName = watermillamqp.GenerateExchangeNameConstant(exchange)

	cfg.Publish.ConfirmDelivery = true
	cfg.Publish.Mandatory = true
	cfg.Publish.Immediate = true

	cfg.Consume.Exclusive = false
	cfg.Consume.NoRequeueOnNack = false

	return cfg
}

// noopTopologyBuilder is a no-op implementation of watermillamqp.TopologyBuilder. The declares are done by the operator.
type noopTopologyBuilder struct{}

func (noopTopologyBuilder) BuildTopology(_ *amqp091.Channel, _ watermillamqp.BuildTopologyParams, _ watermillamqp.Config, _ watermill.LoggerAdapter) error {
	return nil
}

func (noopTopologyBuilder) ExchangeDeclare(_ *amqp091.Channel, _ string, _ watermillamqp.Config) error {
	return nil
}

package configuration

type Config struct {
	Kafka struct {
		ReadTopic  string `yaml:"topic.read" json:"topic-read,omitempty"`
		WriteTopic string `yaml:"topic.write" json:"topic-write,omitempty"`
	}

	Runtime struct {
		StockSymbols string `yaml:"stock.symbols" json:"stock-symbols,omitempty"`
	}

	Operation struct {
		ChannelProvider string `yaml:"channel.provider" json:"channel-provider,omitempty"`
	}

	RabbitMQ struct {
		Host   string `yaml:"host" json:"host,omitempty"`
		Port   int    `yaml:"port" json:"port,omitempty"`
		Queues struct {
			InboundQueue  string `yaml:"inbound" json:"inbound,omitempty"`
			OutboundQueue string `yaml:"outbound" json:"outbound,omitempty"`
		}
	}
}

func (o Config) UseRabbitMQ() bool {
	return o.Operation.ChannelProvider == "rabbitmq"
}

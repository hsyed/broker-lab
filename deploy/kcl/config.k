schema RabbitMQConfig:
    replicas: int = 1

schema TrafficGeneratorConfig:
    loops:           int = 1
    tokensPerMinute: int = 60
    tenantCount:     int = 10

schema SMSBackendConfig:
    prefetch: int = 10

schema BrokerLabConfig:
    rabbitmq:         RabbitMQConfig        = RabbitMQConfig {}
    trafficGenerator: TrafficGeneratorConfig = TrafficGeneratorConfig {}
    smsBackend:       SMSBackendConfig       = SMSBackendConfig {}

_config = BrokerLabConfig {
    rabbitmq = RabbitMQConfig {
        replicas = 1
    }
    trafficGenerator = TrafficGeneratorConfig {
        loops           = 1
        tokensPerMinute = 60
        tenantCount     = 10
    }
    smsBackend = SMSBackendConfig {
        prefetch = 10
    }
}

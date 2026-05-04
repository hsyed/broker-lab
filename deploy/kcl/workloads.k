_lab_namespace    = _rabbitmq_namespace
_lab_image        = "broker-lab"
_lab_metrics_port = 9090

_lab_labels = lambda name {
    {
        app = "broker-lab"
        "app.kubernetes.io/name"      = "broker-lab"
        "app.kubernetes.io/component" = name
    }
}

_rabbitmq_env = [
    {
        name = "RABBITMQ_USERNAME"
        valueFrom.secretKeyRef = {
            name = _rabbitmq_user_secret
            key  = "username"
        }
    }
    {
        name = "RABBITMQ_PASSWORD"
        valueFrom.secretKeyRef = {
            name = _rabbitmq_user_secret
            key  = "password"
        }
    }
    {
        name  = "RABBITMQ_HOST"
        value = _rabbitmq_host
    }
    {
        name  = "RABBITMQ_PORT"
        value = _rabbitmq_port
    }
    {
        name  = "RABBITMQ_URL"
        value = "amqp://$(RABBITMQ_USERNAME):$(RABBITMQ_PASSWORD)@" + _rabbitmq_host + ":" + _rabbitmq_port + "/"
    }
]

_workload = lambda name, extra_args {
    _labels   = _lab_labels(name)
    _all_args = [
        name
        "--metrics-addr"
        ":" + str(_lab_metrics_port)
        "--log-format"
        "json"
    ] + extra_args
    {
        apiVersion = "apps/v1"
        kind       = "Deployment"
        metadata = {
            name      = "broker-lab-" + name
            namespace = _lab_namespace
            labels    = _labels
        }
        spec = {
            replicas = 1
            selector.matchLabels = _labels
            template = {
                metadata.labels = _labels
                spec.containers = [
                    {
                        name  = "broker-lab"
                        image = _lab_image
                        args  = _all_args
                        env   = _rabbitmq_env
                        ports = [{name = "http", containerPort = _lab_metrics_port}]
                        readinessProbe.httpGet = {path = "/healthz", port = "http"}
                        livenessProbe.httpGet  = {path = "/healthz", port = "http"}
                    }
                ]
            }
        }
    }
}

_workload_resources = [
    _workload("traffic-generator", [
        "--rabbit-exchange"
        _rabbitmq_exchange
        "--loops"
        str(_config.trafficGenerator.loops)
        "--tokens-per-minute"
        str(_config.trafficGenerator.tokensPerMinute)
        "--tenant-count"
        str(_config.trafficGenerator.tenantCount)
    ])
    _workload("sms-backend", [
        "--rabbit-exchange"
        _rabbitmq_exchange
        "--rabbit-prefetch"
        str(_config.smsBackend.prefetch)
        "--kafka-brokers"
        _redpanda_broker
    ])
]

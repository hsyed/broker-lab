_app_labels = lambda actor: str -> {str:str} {
    {
        app = "broker-lab"
        "app.kubernetes.io/name" = "broker-lab"
        "app.kubernetes.io/component" = actor
    }
}

_rabbitmq_args = [
    "--rabbit-exchange", _rabbitmq_exchange,
]

_app_args = lambda actor: str -> [str] {
    [
        actor,
        "--metrics-addr", ":" + str(_lab_metrics_port),
        "--log-format", "json",
    ] + (_rabbitmq_args + [
        "--loops", str(_traffic_generators),
        "--tokens-per-minute", str(_traffic_tokens_per_minute),
        "--tenant-count", str(_traffic_tenant_count),
    ] if actor == "traffic-generator" else [
        "--rabbit-exchange", _rabbitmq_exchange,
        "--rabbit-prefetch", str(_sms_backend_prefetch),
    ] if actor == "sms-backend" else [])
}

_rabbitmq_env = [
    {
        name = "RABBITMQ_USERNAME"
        valueFrom = {
            secretKeyRef = {
                name = _rabbitmq_user_secret
                key  = "username"
            }
        }
    }
    {
        name = "RABBITMQ_PASSWORD"
        valueFrom = {
            secretKeyRef = {
                name = _rabbitmq_user_secret
                key  = "password"
            }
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

_app_deployment = lambda actor: str -> {str:any} {
    _labels = _app_labels(actor)
    {
        apiVersion = "apps/v1"
        kind = "Deployment"
        metadata = {
            name = "broker-lab-" + actor
            namespace = _lab_namespace
            labels = _labels
        }
        spec = {
            replicas = 1
            selector = {
                matchLabels = _labels
            }
            template = {
                metadata = {
                    labels = _labels
                }
                spec = {
                    containers = [
                        {
                            name = "broker-lab"
                            image = _lab_image
                            args = _app_args(actor)
                            env = _rabbitmq_env
                            ports = [
                                {
                                    name = "http"
                                    containerPort = _lab_metrics_port
                                }
                            ]
                            readinessProbe = {
                                httpGet = {
                                    path = "/healthz"
                                    port = "http"
                                }
                            }
                            livenessProbe = {
                                httpGet = {
                                    path = "/healthz"
                                    port = "http"
                                }
                            }
                        }
                    ]
                }
            }
        }
    }
}

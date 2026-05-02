_app_labels = lambda actor: str -> {str:str} {
    {
        app = "broker-lab"
        "app.kubernetes.io/name" = "broker-lab"
        "app.kubernetes.io/component" = actor
    }
}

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
                            args = [
                                actor,
                                "--metrics-addr", ":" + str(_lab_metrics_port),
                                "--log-format", "json",
                            ]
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

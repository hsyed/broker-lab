apiVersion = "v1"
kind = "List"
items = [
    {
        apiVersion = "v1"
        kind = "Namespace"
        metadata = {
            name = _lab_namespace
        }
    }
    _app_deployment("producer", "rabbitmq")
    _app_deployment("consumer", "rabbitmq")
] + _rabbitmq_resources + _redpanda_resources + _observability_resources

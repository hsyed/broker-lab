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
    _app_deployment("traffic-generator")
    _app_deployment("sms-backend")
] + _rabbitmq_resources + _redpanda_resources + _observability_resources

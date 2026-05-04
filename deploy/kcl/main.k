apiVersion = "v1"
kind = "List"
_lab_namespace_resources = [] if _lab_namespace == _rabbitmq_namespace else [
    {
        apiVersion = "v1"
        kind = "Namespace"
        metadata = {
            name = _lab_namespace
        }
    }
]

items = _rabbitmq_resources + _lab_namespace_resources + [
    _app_deployment("traffic-generator")
    _app_deployment("sms-backend")
] + _redpanda_resources + _observability_resources

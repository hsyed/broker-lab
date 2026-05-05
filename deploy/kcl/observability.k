import file

# Grafana dashboard ConfigMaps are discovered by the kube-prometheus-stack
# sidecar. The stack is installed with dashboard search across all namespaces.
_rabbitmq_dashboard = {
    apiVersion = "v1"
    kind       = "ConfigMap"
    metadata = {
        name      = "broker-lab-rabbitmq-dashboard"
        namespace = _lab_namespace
        labels.grafana_dashboard = "1"
    }
    data = {
        "broker-lab-rabbitmq.json" = file.read("deploy/kcl/dashboards/broker-lab-rabbitmq.json")
    }
}

_observability_resources = [_rabbitmq_dashboard]

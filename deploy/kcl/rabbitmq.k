_rabbitmq_namespace    = "rabbitmq"
_rabbitmq_cluster_name = "rabbitmq"
_rabbitmq_vhost        = "/"
_rabbitmq_host         = _rabbitmq_cluster_name + "." + _rabbitmq_namespace + ".svc.cluster.local"
_rabbitmq_port         = "5672"
_rabbitmq_user_secret  = _rabbitmq_cluster_name + "-default-user"

_rabbitmq_exchange = "sms.commands"
_rabbitmq_queue    = "sms.commands"
_rabbitmq_dlx      = "sms.commands.dlx"
_rabbitmq_dlq      = "sms.commands.dead"
_rabbitmq_dlq_key  = "dead"

_rmq_cluster_ref = {name = _rabbitmq_cluster_name}

_rabbitmq_cluster_resources = [
    {
        apiVersion = "v1"
        kind = "Namespace"
        metadata.name = _rabbitmq_namespace
    }
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "RabbitmqCluster"
        metadata = {
            name      = _rabbitmq_cluster_name
            namespace = _rabbitmq_namespace
        }
        spec = {
            replicas = _config.rabbitmq.replicas
            resources = {
                requests = {cpu = "500m",  memory = "1Gi"}
                limits   = {cpu = "1000m", memory = "2Gi"}
            }
            persistence.storage = "1Gi"
            rabbitmq.additionalConfig = "prometheus.return_per_object_metrics = true"
        }
    }
    {
        apiVersion = "monitoring.coreos.com/v1"
        kind = "ServiceMonitor"
        metadata = {
            name      = _rabbitmq_cluster_name
            namespace = _rabbitmq_namespace
            labels.release = "kube-prometheus-stack"
        }
        spec = {
            endpoints = [{port = "prometheus"}]
            selector.matchLabels = {
                "app.kubernetes.io/name"      = _rabbitmq_cluster_name
                "app.kubernetes.io/component" = "rabbitmq"
            }
        }
    }
]

_rabbitmq_topology_resources = [
    # sms.commands: primary exchange traffic generators publish to.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Exchange"
        metadata = {
            name      = "sms-commands"
            namespace = _rabbitmq_namespace
        }
        spec = {
            name                     = _rabbitmq_exchange
            vhost                    = _rabbitmq_vhost
            type                     = "fanout"
            durable                  = True
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }

    # sms.commands.dlx: dead-letter exchange; receives rejected/expired commands.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Exchange"
        metadata = {
            name      = "sms-commands-dlx"
            namespace = _rabbitmq_namespace
        }
        spec = {
            name                     = _rabbitmq_dlx
            vhost                    = _rabbitmq_vhost
            type                     = "direct"
            durable                  = True
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }

    # sms.commands: durable work queue; dead letters route to sms.commands.dlx.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Queue"
        metadata = {
            name      = "sms-commands"
            namespace = _rabbitmq_namespace
        }
        spec = {
            name    = _rabbitmq_queue
            vhost   = _rabbitmq_vhost
            durable = True
            arguments = {
                "x-dead-letter-exchange"    = _rabbitmq_dlx
                "x-dead-letter-routing-key" = _rabbitmq_dlq_key
            }
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }

    # sms.commands.dead: holds commands that exhausted backend retries.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Queue"
        metadata = {
            name      = "sms-commands-dead"
            namespace = _rabbitmq_namespace
        }
        spec = {
            name    = _rabbitmq_dlq
            vhost   = _rabbitmq_vhost
            durable = True
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }

    # sms.commands -> sms.commands (fanout).
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Binding"
        metadata = {
            name      = "sms-commands-binding"
            namespace = _rabbitmq_namespace
        }
        spec = {
            source           = _rabbitmq_exchange
            destination      = _rabbitmq_queue
            destinationType  = "queue"
            vhost            = _rabbitmq_vhost
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }

    # sms.commands.dlx -> sms.commands.dead (dead-letter routing).
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Binding"
        metadata = {
            name      = "sms-commands-dead-binding"
            namespace = _rabbitmq_namespace
        }
        spec = {
            source           = _rabbitmq_dlx
            destination      = _rabbitmq_dlq
            destinationType  = "queue"
            vhost            = _rabbitmq_vhost
            routingKey       = _rabbitmq_dlq_key
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }
]

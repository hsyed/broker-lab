_rmq_cluster_ref = {
    name = _rabbitmq_cluster_name
}

_rabbitmq_resources = [
    # Namespace for the broker cluster and topology resources.
    {
        apiVersion = "v1"
        kind = "Namespace"
        metadata = {name = _rabbitmq_namespace}
    }

    # Single-node RabbitmqCluster.  Scale to 3 in Phase 6.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "RabbitmqCluster"
        metadata = {
            name      = _rabbitmq_cluster_name
            namespace = _rabbitmq_namespace
        }
        spec = {
            replicas = 1
            resources = {
                requests = {cpu = "500m",  memory = "1Gi"}
                limits   = {cpu = "1000m", memory = "2Gi"}
            }
            persistence = {
                storage = "1Gi"
            }
            rabbitmq = {
                additionalConfig = "prometheus.return_per_object_metrics = true"
            }
        }
    }

    # --- exchanges ---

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

    # --- queues ---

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

    # --- bindings ---

    # Fan out send commands: sms.commands -> sms.commands.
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

    # Route dead letters: sms.commands.dlx -> sms.commands.dead.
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

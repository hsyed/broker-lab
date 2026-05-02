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
        }
    }

    # --- exchanges ---

    # lab.jobs: primary exchange producers publish to.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Exchange"
        metadata = {
            name      = "lab-jobs"
            namespace = _rabbitmq_namespace
        }
        spec = {
            name                     = _rabbitmq_exchange
            vhost                    = _rabbitmq_vhost
            type                     = "direct"
            durable                  = True
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }

    # lab.jobs.dlx: dead-letter exchange; receives rejected/expired messages.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Exchange"
        metadata = {
            name      = "lab-jobs-dlx"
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

    # lab.jobs.main: durable work queue; dead letters route to lab.jobs.dlx.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Queue"
        metadata = {
            name      = "lab-jobs-main"
            namespace = _rabbitmq_namespace
        }
        spec = {
            name    = _rabbitmq_queue
            vhost   = _rabbitmq_vhost
            durable = True
            arguments = {
                "x-dead-letter-exchange"    = _rabbitmq_dlx
                "x-dead-letter-routing-key" = _rabbitmq_routing_key
            }
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }

    # lab.jobs.dead: holds messages that exhausted consumer retries.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Queue"
        metadata = {
            name      = "lab-jobs-dead"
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

    # Route published messages: lab.jobs -> lab.jobs.main.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Binding"
        metadata = {
            name      = "lab-jobs-main-binding"
            namespace = _rabbitmq_namespace
        }
        spec = {
            source           = _rabbitmq_exchange
            destination      = _rabbitmq_queue
            destinationType  = "queue"
            vhost            = _rabbitmq_vhost
            routingKey       = _rabbitmq_routing_key
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }

    # Route dead letters: lab.jobs.dlx -> lab.jobs.dead.
    {
        apiVersion = "rabbitmq.com/v1beta1"
        kind = "Binding"
        metadata = {
            name      = "lab-jobs-dead-binding"
            namespace = _rabbitmq_namespace
        }
        spec = {
            source           = _rabbitmq_dlx
            destination      = _rabbitmq_dlq
            destinationType  = "queue"
            vhost            = _rabbitmq_vhost
            routingKey       = _rabbitmq_routing_key
            rabbitmqClusterReference = _rmq_cluster_ref
        }
    }
]

# Redpanda operator custom resources (Topic CRDs).
#
# Topics declared here are created by the Redpanda Operator's Topic
# controller via spec.cluster.clusterRef, which references the Redpanda
# cluster CR directly. The operator resolves broker addresses from the
# cluster resource automatically.
#
# Event keys are assigned by the publisher (SMSBackend):
#   sms.commands.processed -> tenant_id (billing cares about tenant ordering)
#   sms.provider.events    -> provider  (SLA cares about provider health)
#
# SMSCommandProcessedEvent carries a status field so billing can distinguish
# successful delivery, invalid recipient, provider timeout, rate-limited,
# and other outcomes.
_redpanda_namespace = "rabbitmq"
_redpanda_broker = "redpanda." + _redpanda_namespace + ".svc.cluster.local:9093"

# Redpanda cluster: a simple 3-broker cluster managed by the operator.
_redpanda_cluster_resources = [
    {
        apiVersion = "cluster.redpanda.com/v1alpha2"
        kind = "Redpanda"
        metadata = {
            name = "redpanda"
            namespace = _redpanda_namespace
        }
        spec = {
            clusterSpec = {
                statefulset = {
                    initContainers = {
                        setDataDirOwnership = {enabled = True}
                    }
                }
            }
        }
    }
]

_redpanda_topic = lambda name, partitions, replicationFactor {
    {
        apiVersion = "cluster.redpanda.com/v1alpha2"
        kind = "Topic"
        metadata = {
            name = name
            namespace = _redpanda_namespace
        }
        spec = {
            cluster.clusterRef = {
                name = "redpanda"
            }
            # Optional: group and kind default to "cluster.redpanda.com" and "Redpanda".
            partitions = partitions
            replicationFactor = replicationFactor
        }
    }
}

_redpanda_topic_resources = [
    # Processed command events consumed by the billing processor.
    _redpanda_topic("sms.commands.processed", partitions=3, replicationFactor=3)
    # Provider/upstream events consumed by the SLA processor.
    _redpanda_topic("sms.provider.events", partitions=3, replicationFactor=3)
]

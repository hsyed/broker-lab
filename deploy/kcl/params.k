_lab_namespace = "rabbitmq"
_lab_image = "broker-lab"
_lab_metrics_port = 9090

_rabbitmq_namespace    = "rabbitmq"
_rabbitmq_cluster_name = "rabbitmq"
_rabbitmq_host         = _rabbitmq_cluster_name + "." + _rabbitmq_namespace + ".svc.cluster.local"
_rabbitmq_port         = "5672"
_rabbitmq_user_secret  = _rabbitmq_cluster_name + "-default-user"
_rabbitmq_vhost        = "/"
_rabbitmq_exchange     = "sms.commands"
_rabbitmq_queue        = "sms.commands.send"
_rabbitmq_dlx          = "sms.commands.dlx"
_rabbitmq_dlq          = "sms.commands.dead"
_rabbitmq_dlq_key      = "dead"

_traffic_generators        = 1
_traffic_tokens_per_minute = 60
_traffic_tenant_count      = 10
_sms_backend_prefetch      = 10

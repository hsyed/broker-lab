load('ext://ko', 'ko_build')

local_resource(
    'kind-context',
    cmd='kubectl config use-context kind-broker-lab',
    auto_init=False,
)

ko_build(
    'broker-lab',
    './cmd/broker-lab',
    deps=[
        '.ko.yaml',
        'go.mod',
        'go.sum',
        'cmd/broker-lab',
    ],
)

k8s_yaml(local('kcl run deploy/kcl'))

k8s_resource(
    'broker-lab-traffic-generator',
    port_forwards=['9091:9090'],
    labels=['broker-lab'],
)

k8s_resource(
    'broker-lab-sms-backend',
    port_forwards=['9092:9090'],
    labels=['broker-lab'],
)

local_resource(
    'rabbitmq-management-forward',
    serve_cmd='./hack/setup-rabbitmq-port-forward',
    labels=['rabbitmq'],
)

# RabbitMQ, Redpanda, Go, Tilt Lab Plan

## Goal

Build a small local reliability lab using kind, Tilt, Go, RabbitMQ, and later Redpanda.

The lab should make broker semantics visible:

- RabbitMQ: queues, acknowledgements, prefetch, redelivery, dead-lettering, backpressure, and broker/client observability.
- Redpanda: topics, partitions, offsets, consumer groups, replay, ordering by key, lag, and Kafka-compatible client behavior.
- Go client modes: timeouts, reconnects, retries, idempotency, graceful shutdown, metrics, and logs.
- Kubernetes/Tilt: fast local iteration with realistic deployment shape.

Start with RabbitMQ.

## Working Assumptions

- Kubernetes runs in kind.
- Host machine has an Intel i9-9900K and 96 GB RAM.
- The kind cluster can be multi-node from day one: one control-plane and three workers.
- Tilt owns the local dev loop.
- RabbitMQ runs in-cluster via the official RabbitMQ Cluster Operator.
- Redpanda runs in-cluster via the Redpanda Operator when that phase starts.
- One Go binary is built as a container and deployed to kind by Tilt.
- Runtime behavior is selected by domain actor command: `traffic-generator`, `sms-backend`, `billing-processor`, or `sla-processor`.
- Kubernetes manifests provide broker endpoints, credentials, queue/topic names, and mode-specific flags.
- Kubernetes manifests are authored in KCL and rendered/applied by Tilt.
- Use the operator path for both RabbitMQ and Redpanda.
- Tilt may install operator manifests or Helm charts for the operators, but the broker clusters themselves should be declared with custom resources.
- Keep KCL simple and mostly flat for the first pass.
- Use small shared KCL helpers only for repeated app deployment shape and common labels.
- Prefer single-node broker clusters first, then expand to multi-node/quorum behavior once the basics are understood.
- Observability should be added early enough that every experiment has metrics/logs to inspect.

## Host And Cluster Budget

Use the host capacity to make the Kubernetes environment realistic, but keep broker workloads small until each concept is clear.

Default kind shape:

```text
1 control-plane node
3 worker nodes
```

Initial broker shape:

```text
RabbitMQ:  1-node RabbitmqCluster
Redpanda:  1-node Redpanda cluster later
```

Realism phases:

```text
RabbitMQ:  scale to 3 nodes and use quorum queues
Redpanda:  scale to 3 nodes and test partition/replication behavior
```

Starting resource targets:

```text
RabbitMQ single-node:   1-2 CPU, 1-2 GiB RAM
RabbitMQ three-node:    1 CPU each, 1-2 GiB RAM each
Redpanda single-node:   2 CPU, 4 GiB RAM
Redpanda three-node:    2 CPU each, 4 GiB RAM each
Prometheus/Grafana:     1-2 GiB RAM total to start
```

Run one broker family seriously at a time. The host can likely run both, but learning is cleaner when the metrics and failure modes are not competing for attention.

## Repository Shape

Target structure:

```text
.
├── Plan.md
├── Tiltfile
├── .ko.yaml
├── go.mod
├── hack
│   ├── up
│   └── down
├── cmd
│   └── broker-lab
│       ├── main.go
│       ├── runtime.go
│       ├── rabbitmq
│       │   └── command.go
│       └── redpanda
│           └── command.go
├── deploy
│   ├── kind
│   │   └── cluster.yaml
│   └── kcl
│       ├── main.k
│       ├── params.k
│       ├── app.k
│       ├── rabbitmq.k
│       ├── redpanda.k
│       └── observability.k
└── doc
```

## KCL Manifest Shape

Start with one KCL entry point:

```text
deploy/kcl/main.k
```

Keep the first pass direct:

- `params.k`: image name, namespaces, broker names, endpoint names, queue/topic names, resource defaults.
- `rabbitmq.k`: `RabbitmqCluster` custom resource plus any RabbitMQ-specific app wiring.
- `app.k`: a small helper for actor Deployments that share image, labels, env, ports, and probes.
- `observability.k`: empty or minimal at first; add Prometheus/Grafana later.
- `redpanda.k`: placeholder first, later Redpanda custom resources and topic resources.

Do not build a large abstraction layer. The KCL should stay readable by opening `main.k` and following only one or two files.

Tilt should render KCL and apply the generated manifests. The exact command can be chosen during implementation, for example:

```sh
kcl run deploy/kcl
```

Operator installation lives in `hack/up` rather than KCL or Tilt because operators bring their own CRDs/RBAC and are cluster prerequisites. Keep the custom resources in KCL.

Expected bootstrap and Tilt order:

1. `hack/up` creates or selects the kind cluster.
2. `hack/up` installs cert-manager.
3. `hack/up` installs RabbitMQ Cluster Operator and Messaging Topology Operator.
4. Tilt builds the Go app image with ko.
5. Tilt renders/applies KCL for namespace, `RabbitmqCluster`, topology resources, traffic generator, and SMS backend.
6. Later `hack/up` can install Redpanda Operator before KCL renders Redpanda custom resources.

## CLI Shape

Use one binary everywhere:

```sh
broker-lab traffic-generator
broker-lab sms-backend
broker-lab billing-processor
broker-lab sla-processor
```

Common config:

```sh
--metrics-addr :9090
--log-format json
```

CLI package shape:

- `cmd/broker-lab/main.go`: application entrypoint and top-level command wiring.
- `cmd/broker-lab/runtime.go`: shared runtime, config, logging, health, metrics, and actor handlers.
- `cmd/broker-lab/rabbitmq/command.go`: RabbitMQ-backed actor commands: `traffic-generator` and `sms-backend`.
- `cmd/broker-lab/redpanda/command.go`: Redpanda-backed actor commands: `billing-processor` and `sla-processor`.

RabbitMQ config (queue, DLX, and bindings are declared by the Messaging Topology Operator, not the app):

```sh
--rabbit-url amqp://user:pass@rabbitmq.rabbitmq.svc.cluster.local:5672/
--rabbit-exchange sms.commands
--rabbit-prefetch 10
```

Producer load config:

```sh
--rate 10
--count 1000
--payload-bytes 512
--poison-rate 0
--duplicate-rate 0
```

The manifests should own the concrete endpoint values. Local command examples can use port-forwarded endpoints, but in-cluster deployments should not require code changes.

## Phase 1: Local Cluster And Tilt Skeleton

Deliverables:

- `hack/up`
- `hack/down`
- `deploy/kind/cluster.yaml`
- kind cluster with one control-plane and three worker nodes.
- `Tiltfile`
- `.ko.yaml`
- `go.mod`
- `cmd/broker-lab/main.go`
- `cmd/broker-lab/runtime.go`
- `cmd/broker-lab/rabbitmq/command.go`
- `cmd/broker-lab/redpanda/command.go`
- namespace for the lab
- stub `broker-lab` Go binary built into an image with `ko` and deployed through Tilt

Stub behavior:

- Accept actor commands `traffic-generator`, `sms-backend`, `billing-processor`, and `sla-processor`.
- Accept common flags such as `--metrics-addr` and `--log-format`.
- Log the selected actor/config.
- Serve a basic `/healthz` endpoint.
- Serve a basic `/metrics` endpoint, even if it only exposes build/runtime placeholders at first.
- Exit clearly on unsupported actor command.

Image build:

- Use `ko` to compile and package the Go binary.
- Tilt should invoke `ko build --local` from local source and load the image into kind.
- Do not rely on a prebuilt binary copied from the host.
- Do not keep a Dockerfile for the app unless a later experiment specifically needs one.

Commands to support:

```sh
./hack/up
./hack/down
```

`hack/up` should:

- create the kind cluster if it does not already exist
- use `deploy/kind/cluster.yaml`
- start `tilt up`

`hack/down` should:

- stop Tilt-managed resources where practical
- delete the `broker-lab` kind cluster

The underlying commands should stay boring and visible inside the scripts:

```sh
kind create cluster --name broker-lab --config deploy/kind/cluster.yaml
tilt up
kind delete cluster --name broker-lab
```

Acceptance checks:

- kind cluster starts cleanly.
- Tilt builds the `broker-lab` image using `ko`.
- Tilt deploys the stub `broker-lab` container.
- Logs are visible in Tilt.
- `/healthz` is reachable through a Tilt port-forward.
- Port forwards are documented in the Tilt UI.

## Phase 2: RabbitMQ Operator Deployment

Start with the official RabbitMQ Cluster Operator and a simple single-node `RabbitmqCluster` so the client behavior is easy to inspect.

Deliverables:

- RabbitMQ Cluster Operator installed by Tilt.
- `RabbitmqCluster` custom resource rendered from KCL.
- Operator-created RabbitMQ StatefulSet and Service.
- Management UI port-forward.
- Operator-managed default credentials Secret.
- A durable work queue.
- A dead-letter exchange and dead-letter queue.

Initial topology:

```text
exchange: sms.commands
queue:    sms.commands.send
dlx:      sms.commands.dlx
queue:    sms.commands.dead
```

Acceptance checks:

- `rabbitmqclusters.rabbitmq.com` CRD exists.
- `RabbitmqCluster` reports ready status.
- RabbitMQ management UI is reachable.
- Traffic generator can publish to `sms.commands`.
- SMS backend can receive from `sms.commands.send`.
- Failed commands can land in `sms.commands.dead`.

## Phase 3: Traffic Generator Mode

Build `cmd/broker-lab` with `traffic-generator`.

Features:

- Publish JSON messages with `message_id`, `correlation_id`, `created_at`, and payload.
- Use durable exchange/queue declarations.
- Mark messages persistent.
- Enable publisher confirms.
- Use context timeout per publish.
- Retry connection setup with exponential backoff.
- Expose Prometheus metrics on `/metrics`.
- Emit structured logs.
- Read RabbitMQ endpoint and topology from CLI flags/env populated by manifests.

Metrics:

- `rabbit_publish_total`
- `rabbit_publish_errors_total`
- `rabbit_publish_confirm_seconds`
- `rabbit_reconnects_total`

Experiments:

- Kill RabbitMQ pod while producer is running.
- Publish with RabbitMQ unavailable.
- Restart RabbitMQ and watch reconnect behavior.
- Compare "write accepted by TCP" vs "publisher confirm received".

Lesson:

Publisher confirms are the point where the producer can reason about broker acceptance. Ambiguous publish outcomes still require idempotency.

## Phase 4: SMS Backend

Build `cmd/broker-lab` with `sms-backend`.

Features:

- Manual acknowledgements.
- Configurable prefetch.
- Graceful shutdown.
- Simulated processing latency.
- Simulated processing failure.
- Reject/nack behavior.
- Dead-letter after retry limit.
- Idempotency store, initially in memory.
- Prometheus metrics on `/metrics`.
- Structured logs with `message_id` and `correlation_id`.
Read RabbitMQ endpoint, exchange, and prefetch from CLI flags/env populated by manifests. Queue and DLX topology is declared by the Messaging Topology Operator via KCL.

Metrics:

- `rabbit_consume_total`
- `rabbit_consume_errors_total`
- `rabbit_ack_total`
- `rabbit_nack_total`
- `rabbit_redelivered_total`
- `rabbit_processing_seconds`
- `rabbit_inflight_messages`

Experiments:

- Crash consumer before ack.
- Run with prefetch `1`, `10`, and `100`.
- Add processing delay and watch queue depth grow.
- Send poison messages and verify dead-letter behavior.
- Run multiple consumers and observe ordering tradeoffs.

Lesson:

RabbitMQ progress is ack-driven per message. Backpressure and duplicate handling are client design problems as much as broker configuration problems.

## Phase 5: RabbitMQ Observability

Add enough observability to support SRE-style debugging.

Deliverables:

- RabbitMQ Prometheus metrics endpoint or exporter.
- Prometheus in-cluster, or lightweight scrape from Tilt if faster.
- Basic Grafana dashboard if time allows.
- Runbook notes in `doc/rabbitmq-runbook.md`.

Key broker signals:

- queue ready messages
- unacknowledged messages
- publish rate
- deliver/get rate
- ack rate
- redelivery rate
- consumer count
- connection count
- channel count
- memory alarm
- disk alarm
- file descriptors
- socket descriptors
- Erlang scheduler utilization if available

Useful SLO candidates:

- Publish success ratio.
- Publisher confirm latency.
- Time from message creation to successful ack.
- Queue age for oldest ready message.
- Dead-letter rate.
- Consumer availability.

Experiments:

- Consumer slowdown.
- Consumer crash loop.
- Producer burst.
- Producer-generated poison messages.
- RabbitMQ restart.
- Disk pressure simulation if practical in kind.

Lesson:

Queue depth alone is not enough. Queue age, consumer health, ack rate, redelivery rate, and publish confirm latency tell a much clearer reliability story.

## Phase 6: RabbitMQ On Kubernetes Realism

Move from single-node basics toward production-like concerns.

Deliverables:

- Scale `RabbitmqCluster` from one node to three nodes.
- Quorum queue version of `sms.commands.send`.
- Pod anti-affinity or topology spread.
- PodDisruptionBudget.
- Persistent volumes.
- Capture useful `RabbitmqCluster` status fields and operator events in the runbook.

Experiments:

- Delete a RabbitMQ pod.
- Delete the queue leader pod.
- Drain a kind worker node if using multi-node kind.
- Observe quorum behavior.
- Compare classic durable queue vs quorum queue behavior.
- Inspect the `RabbitmqCluster` status, generated StatefulSet, Services, Pods, PVCs, and operator logs during failures.

Lesson:

RabbitMQ in Kubernetes can work well, but it must be treated as a stateful clustered system. Storage, quorum, scheduling, disruption budgets, and client reconnect behavior matter.

## Phase 7: Add Redpanda

Only start this after RabbitMQ traffic-generator/SMS-backend experiments are useful.

Deliverables:

- Redpanda Operator installed by Tilt.
- Redpanda cluster custom resource rendered from KCL.
- Topic custom resource for `lab.events` if supported by the chosen operator version.
- Operator-created Redpanda StatefulSet, Services, and PVCs.
- Extend `broker-lab billing-processor`.
- Extend `broker-lab sla-processor`.
- Kafka-compatible Go client, likely `franz-go`.
- Capture useful Redpanda custom resource status fields and operator events in the runbook.

Topic:

```text
lab.events
```

Features:

- Keyed events.
- Consumer group.
- Explicit offset commits.
- Configurable partition count.
- Metrics and logs matching RabbitMQ style where possible.

Experiments:

- Confirm the Redpanda CRD exists and the Redpanda custom resource reports ready status.
- Publish by key and observe ordering.
- Restart consumer before and after offset commit.
- Slow consumer and observe lag.
- Increase partitions and observe parallelism.
- Compare replay behavior against RabbitMQ redelivery.
- Inspect Redpanda custom resource status, generated StatefulSet, Services, Pods, PVCs, and operator logs during failures.

Lesson:

Redpanda/Kafka progress is offset-driven per consumer group. It is a durable event log, so replay, retention, partitioning, and ordering by key are central design choices.

Redpanda config:

```sh
--redpanda-brokers redpanda.redpanda.svc.cluster.local:9092
--redpanda-topic lab.events
--redpanda-group broker-lab
--redpanda-client-id broker-lab
```

## Phase 8: Side-By-Side Comparison

Create one scenario implemented both ways:

```text
order-created -> risk-check -> order-accepted/order-rejected
```

Compare:

- How work is distributed.
- How progress is tracked.
- How duplicates happen.
- How replay works.
- How ordering is preserved or lost.
- How backpressure appears.
- What alerts are useful.
- What failure modes are operationally surprising.

Output:

- `doc/rabbitmq-vs-redpanda.md`
- architecture sketch
- SLO examples
- incident-response notes

## RabbitMQ Questions To Answer While Building

- What exactly does publisher confirm guarantee?
- What happens if the producer times out waiting for confirm?
- What happens if a consumer dies after processing but before ack?
- How does prefetch change throughput and failure blast radius?
- How do dead-letter exchanges interact with retries?
- How do quorum queues change latency, safety, and operational behavior?
- What metrics distinguish a slow consumer from a broken consumer?
- What metrics distinguish a broker bottleneck from an application bottleneck?
- What alerts would page someone vs only create a ticket?

## Redpanda Questions To Answer Later

- What is the partition key and why?
- What ordering guarantee does the consumer actually get?
- When are offsets committed?
- What happens when processing succeeds but offset commit fails?
- What happens when offset commit succeeds but downstream processing fails?
- How should consumer lag be interpreted?
- How does retention affect recovery?
- How does replay interact with idempotency?

## First Implementation Step

Start with Phase 1 and Phase 2:

1. Create kind config.
2. Create Tiltfile.
3. Deploy RabbitMQ.
4. Expose the management UI.
5. Add a minimal `broker-lab traffic-generator` mode that publishes one persistent `SendSMSCommand` with publisher confirms.
6. Add manifests for `traffic-generator` and `sms-backend` using the same image with different args.

Do not add Redpanda until RabbitMQ failure experiments are working.

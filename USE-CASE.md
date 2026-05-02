# SMS Backend Lab Use Case

This lab is a tiny async bulk SMS backend built to make broker behavior impossible to ignore.

Not a slideware architecture. Not a production blueprint. A deliberately noisy machine for learning RabbitMQ, Redpanda, Go handlers, Kubernetes operators, and telemetry under pressure.

## The Cast

There are three actors.

### 1. Synthetic Traffic Generator

The traffic generator injects `SendSMSCommand` messages into RabbitMQ.

It is fake client traffic with knobs. The knobs matter because the point is to create load shapes that make queues, lag, retries, latency, and failures visible.

Traffic shape:

```text
n generators
r tokens per minute
```

Example:

```text
generators = 4
tokens_per_minute = 1200
```

That means four synthetic generators share or independently produce traffic according to the configured rate. Exact implementation can be decided when we build it, but the mental model is clear: turn the dial, watch the system breathe.

The generator publishes to RabbitMQ:

```text
exchange: sms.commands
routing key: sms.send
message: SendSMSCommand
```

### 2. SMSBackend

`SMSBackend` consumes `SendSMSCommand` messages from RabbitMQ.

The command is async and best effort. This is bulk SMS: cheap unit economics, no heroic per-message ceremony, but still a real SLA with clients. That tension is the whole fun little pressure cooker.

For each command it performs a synthetic provider RPC. The RPC is intentionally annoying:

- sometimes fast
- sometimes slow
- sometimes fails
- sometimes times out
- maybe later gets tenant-specific bad behavior

After the fake RPC, `SMSBackend` publishes result events to Redpanda:

- `SMSCommandProcessedEvent` events for the billing system
- `SMSProviderEvent` events for a separate SLA-with-upstream system

The RabbitMQ side is the work dispatcher. The Redpanda side is the event log.

### 3. Billing And SLA Processors

Billing and SLA processors consume from Redpanda.

They are downstream readers, not part of the first RabbitMQ lesson. We will decide the actual demo and architecture when we get there.

For now, the important point is this:

- billing reads processed command events
- SLA reads upstream/provider events and calculates whether client-facing SLA promises are getting spicy
- both consume partitioned Redpanda topics
- both expose lag, throughput, and handler telemetry

## Message Flow

```text
synthetic-traffic-generator
  -> RabbitMQ exchange sms.commands
  -> RabbitMQ queue sms.commands.send
  -> SMSBackend
  -> synthetic provider RPC
  -> Redpanda topic sms.commands.processed
  -> Redpanda topic sms.provider.events
  -> billing processor / SLA processor
```

RabbitMQ answers:

```text
Can the backend keep up with incoming work?
What is queued?
What is unacked?
What gets redelivered?
What gets dead-lettered?
```

Redpanda answers:

```text
What happened?
Can downstream processors replay it?
How much lag exists?
How does partitioning by tenant behave?
```

## Keys And Partitioning

Every message has a tenant id.

```text
tenant_id = client tenant / customer / account
```

When `SMSBackend` writes to Redpanda, that tenant id becomes the Redpanda message key. That means tenant-local ordering should hold within a partition, and tenant distribution should become visible in topic partition metrics.

Early phases should keep this simple:

```text
Redpanda key = tenant_id
```

Later, we can make this more interesting with explicit sharding.

## Late-Phase Sharding

Do not build the sharding trick early.

Toward the end of the lab, add a real sharding technique:

- processors discover shards at runtime
- shard ownership can change as processors scale
- processors do not hard-code their shard list
- telemetry shows shard assignment, lag by shard, and rebalance behavior

This belongs near the end because it is a higher-order lesson. First we need the basic broker truth table:

```text
RabbitMQ dispatches work.
SMSBackend handles work.
Redpanda records outcomes.
Processors consume outcomes.
Telemetry proves or disproves what we think is happening.
```

## RabbitMQ Topology

Initial topology:

```text
exchange: sms.commands
type: direct
durable: true

queue: sms.commands.send
durable: true
routing key: sms.send
```

Dead-letter topology, after the first useful loop:

```text
exchange: sms.commands.dlx
type: direct
durable: true

queue: sms.commands.dead
durable: true
routing key: sms.dead
```

Knobs worth exposing:

- queue type
- prefetch
- ack timeout behavior
- retry strategy
- dead-letter exchange
- dead-letter routing key
- worker replicas

RabbitMQ is where we learn work-queue pressure. Queue depth, unacked messages, redeliveries, and dead letters should be obvious on dashboards.

## Redpanda Topics

Initial topics:

```text
sms.commands.processed
sms.provider.events
```

`sms.commands.processed` carries `SMSCommandProcessedEvent` events for the billing system.

`sms.provider.events` carries `SMSProviderEvent` events for provider/upstream SLA analysis.

Both use:

```text
key = tenant_id
```

We can split or rename later if the demo asks for it. No need to cosplay a billing department before the pipeline exists.

## Message Contracts

The first pass keeps message contracts boring. Trace/correlation metadata can ride in broker headers and OpenTelemetry context later.

`SendSMSCommand`:

```json
{
  "id": "cmd_01HR...",
  "tenant_id": "tenant_a",
  "recipient": "+15551234567",
  "sender": "ACME",
  "body": "Your login code is 123456",
  "requested_at": "2026-05-02T12:00:00Z"
}
```

`SMSCommandProcessedEvent`:

```json
{
  "command_id": "cmd_01HR...",
  "tenant_id": "tenant_a",
  "provider": "synthetic",
  "provider_message_id": "provider_01HR...",
  "provider_duration_ms": 184,
  "request_at": "2026-05-02T12:00:00Z",
  "processed_at": "2026-05-02T12:00:01Z"
}
```

`SMSProviderEvent`:

```json
{
  "command_id": "cmd_01HR...",
  "provider": "synthetic",
  "provider_message_id": "provider_01HR...",
  "provider_duration_ms": 2400,
  "status": "timeout",
  "error_message": "provider timed out"
}
```

Do not put phone numbers, message bodies, or message ids into metric labels. Logs can carry ids. Metrics get bounded labels.

Field meanings:

- `id`: id of the requested send operation. Stable across attempts for the same command.
- `command_id`: event-side reference back to the original command id.
- `tenant_id`: client tenant/customer/account id. This becomes the Redpanda partition key.
- `recipient`: synthetic destination phone number.
- `sender`: synthetic sender id or originator.
- `body`: synthetic SMS content.
- `requested_at`: time the synthetic client created the async send command.
- `provider`: upstream provider name. Usually `synthetic` in the lab.
- `provider_message_id`: upstream provider's accepted message id for successful processing.
- `provider_duration_ms`: provider call duration in milliseconds.
- `request_at`: copied command request time for billing/client-SLA latency calculations.
- `processed_at`: time `SMSBackend` finished a successful provider call.
- `status`: bounded provider outcome such as `accepted`, `timeout`, `failed`, or `rate_limited`.
- `error_message`: human-readable provider detail for logs and inspection, not for metric labels.

## Synthetic Provider RPC

The provider is fake on purpose.

It should create telemetry-rich behavior:

- normal latency
- long-tail latency
- transient failures
- permanent failures
- timeouts
- maybe tenant-specific degradation later

Useful flags:

```text
--provider-min-latency 50ms
--provider-max-latency 2500ms
--provider-failure-rate 0.05
--provider-timeout-rate 0.02
--provider-slow-rate 0.10
```

Failure classes:

```text
provider_timeout
provider_5xx
provider_rate_limited
invalid_recipient
transient_network_error
```

The simulator should be predictable enough to test and weird enough to make p95/p99 charts interesting.

## Delivery Semantics

Start with at-least-once.

The `SMSBackend` loop should be:

```text
consume SendSMSCommand from RabbitMQ
run synthetic provider RPC
publish result event or events to Redpanda
ack RabbitMQ message only after the result publish succeeds
```

The useful failure case:

```text
SMSBackend publishes to Redpanda
SMSBackend crashes before acking RabbitMQ
RabbitMQ redelivers the SendSMSCommand
duplicate outcome is possible
```

Good. That is the lesson.

`id` / `command_id` are idempotency handles. We should make duplicates visible instead of pretending we avoided them with vibes.

## Telemetry

The system should answer blunt questions:

- how hard is the generator pushing?
- how deep is the RabbitMQ queue?
- how many messages are unacked?
- how many backend handlers are in flight?
- how slow is the synthetic provider?
- what is the failure rate by class?
- how often do we nack or redeliver?
- are Redpanda processed-command and provider-event topics receiving events?
- what is the downstream processor lag?
- does the broker view match the app view?

Generator metrics:

- `sms_commands_published_total`
- `sms_command_publish_errors_total`
- `sms_command_publish_duration_seconds`
- `sms_generator_tokens_available`
- `sms_generator_rate_limited_total`

SMSBackend metrics:

- `sms_commands_consumed_total`
- `sms_commands_inflight`
- `sms_provider_rpc_duration_seconds`
- `sms_provider_rpc_errors_total`
- `sms_provider_rpc_success_total`
- `sms_redpanda_events_published_total`
- `sms_redpanda_publish_errors_total`
- `sms_rabbitmq_ack_total`
- `sms_rabbitmq_nack_total`
- `sms_backend_processing_duration_seconds`

Processor metrics, later:

- `sms_processor_events_consumed_total`
- `sms_processor_handler_duration_seconds`
- `sms_processor_errors_total`
- `sms_processor_lag`
- `sms_processor_shards_owned`, late phase

Useful labels:

- `actor`
- `tenant_id`, only if cardinality is intentionally bounded for the experiment
- `provider`
- `status`
- `topic`
- `queue`

## Tracing

A good trace should look like this:

```text
generator publishes SendSMSCommand to RabbitMQ
SMSBackend consumes SendSMSCommand
SMSBackend handler runs
synthetic provider RPC runs
SMSBackend publishes SMSCommandProcessedEvent or SMSProviderEvent to Redpanda
SMSBackend acks RabbitMQ message
processor consumes Redpanda event, later
```

Use OpenTelemetry messaging conventions where practical:

```text
messaging.system = rabbitmq
messaging.system = kafka
messaging.destination.name
messaging.operation.type
messaging.message.id
messaging.consumer.group.name
```

Redpanda uses Kafka conventions because the client protocol is Kafka.

## Kubernetes Shape

Initial deployments:

```text
sms-traffic-generator
sms-backend
```

Later deployments:

```text
sms-billing-processor
sms-sla-processor
```

Infrastructure:

```text
RabbitMQ Cluster Operator
RabbitMQ Topology Operator
RabbitMQ cluster
Redpanda Operator
Redpanda cluster
kube-prometheus-stack
```

Keep the Kubernetes surface real:

- operators install the brokers
- KCL declares app deployments and broker resources
- Tilt builds the Go image with ko
- manifests configure endpoints, queue names, topic names, rates, and failure knobs

## Experiments

Generator experiments:

- raise `n`
- raise `r`
- make bursty traffic
- pin traffic to one tenant
- spread traffic across many tenants

RabbitMQ experiments:

- vary prefetch
- vary backend replicas
- crash `SMSBackend` mid-handler
- make Redpanda publishing fail and watch RabbitMQ not ack
- poison a command and dead-letter it

Provider experiments:

- crank latency
- crank failure rate
- make one tenant slow
- make one tenant fail
- compare transient and permanent failures

Redpanda experiments:

- verify tenant-id partitioning
- replay processed command events
- replay provider events
- slow down processors and watch lag
- compare lag by topic and partition

Late sharding experiments:

- processors discover shards at runtime
- scale processors up and down
- observe shard assignment changes
- measure lag per shard
- decide how shard ownership should behave under failure

## Implementation Phases

Phase 1:

- traffic generator publishes `SendSMSCommand` messages to RabbitMQ
- `SMSBackend` consumes and logs commands
- expose basic metrics

Phase 2:

- add synthetic provider RPC
- record latency, success, and failure metrics
- ack/nack deliberately

Phase 3:

- add Redpanda
- publish `SMSCommandProcessedEvent` and `SMSProviderEvent` events with `tenant_id` as the Redpanda key

Phase 4:

- add simple billing and SLA processors
- keep their behavior boring until the metrics are useful

Phase 5:

- add dashboards and traces
- compare RabbitMQ, Redpanda, and app telemetry

Phase 6:

- implement runtime shard discovery for processors
- test scaling, ownership, and lag by shard

Do not start with Phase 6 brain. Earn the weird stuff by first making the simple loop observable.

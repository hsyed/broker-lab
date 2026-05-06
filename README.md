# broker-lab

Local multi-node broker lab. Redpanda, RabbitMQ, Go tooling, K8s from scratch.

## Goals

1. Set up a local K8s dev loop from scratch with Tilt.
2. Get experience with RabbitMQ and Redpanda operators.
3. Get experience with metrics exported by both brokers.
4. Get experience with Go libraries for both brokers — try higher-level libs,
   find something more instrumentable.
5. Explore the 1 exchange → N queues scale-out pattern with RabbitMQ.
6. Organise a large Tilt project with a multi-node kind backend.
7. Try DeepSeek v4 + opencode and DeepSeek v4 + Zed.
8. Try Inspektor Gadget.
9. Try KCL in a POC.

## Layout

```
broker-lab/
├── deploy/       # KCL manifests, tilt
├── doc/          # use case, plan, and progress docs
├── hack/         # setup scripts, infra bootstrapping
└── private/      # notes, experiments
```

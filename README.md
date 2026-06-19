# infra reliability lab
 A small go based inference service stub used to simulate latency and memory pressure.

## Prerequisites

This project expects the following tools to be installed locally:

- Docker
- kind
- kubectl
- Helm

Docker must be running before creating the kind cluster.

## Run the local Kubernetes demo

Run the setup script to bootstrap the full local setup:

```bash
./scripts/up.sh
```

After the script completes, wait a few seconds for the pods to become ready. The service will be available at:

```text
http://localhost:8080
```

Test the endpoints:

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
curl -X POST http://localhost:8080/predict
curl http://localhost:8080/metrics
```

To apply chart or values changes after the first deploy, run:

```bash
./scripts/upgrade.sh
```

To delete the local kind cluster, run:

```bash
./scripts/down.sh
```

## Application Configuration
- `PORT` - port the server listens on (default: `8080`)
- `LATENCY_MS` - simulated latency on each `/predict` request in milliseconds (default: `0`, no delay)
- `MEMORY_MB` - megabytes of memory allocated and held during each `/predict` request (default: `0`, no extra memory)

## Endpoints
- `POST /predict` - simulates an inference response
- `GET /healthz`  - liveness endpoint
- `GET /readyz`   - readiness endpoint
- `GET /metrics`  - metrics endpoint



## Design choices

### Image build

I used a multi stage Docker build so the Go toolchain only exists in the build stage and does not get copied into the runtime image. The build stage uses the Alpine-based Go image to keep the builder smaller and faster to pull locally.

For the runtime image, I used `scratch` because the service is a statically compiled Go binary and only needs the compiled server binary to run. I first tested an Alpine runtime image, but switching to `scratch` reduced the image size from about 36 MB to about 23 MB.

### Local Kubernetes

I decided to go with a kind cluster because it is lightweight, easy to run locally, and simple for someone else to reproduce. I also pinned the kind node image version in the cluster config so the Kubernetes version is explicit instead of depending on whatever default kind happens to use locally.

Since kind runs Kubernetes nodes as Docker containers, exposing the application as a NodePort service alone is not enough to make it reachable from the host machine.

To handle that, I used a kind config file with an extra port mapping from the kind node’s NodePort `30080` to `localhost:8080` on the host. This lets the reviewer access the service directly at `http://localhost:8080` without needing to keep a `kubectl port-forward` session running.

I favored this over port-forwarding because port-forward is useful for quick debugging, but it is less stable as the main access path for a repeatable local setup.

### Helm

I used Helm because it keeps the Kubernetes manifests configurable while still being easy to run locally. For this task, I started with the output from `helm create` and trimmed it down to fit this use case instead of writing every template from scratch.

The base `values.yaml` keeps the chart defaults simple, while `values.deploy.yaml` is the local demo profile used by the deployment scripts. That file enables the settings I want for this exercise, including the NodePort service, two replicas, probes, resource settings, CPU-based autoscaling, and the PodDisruptionBudget.

This keeps the chart reusable while making the demo path explicit and repeatable.

### Service exposure

For the local demo, the chart exposes the application through a NodePort service so it can be reached at `http://localhost:8080` through the kind port mapping.

In a real environment, I would expose this through an ingress or Gateway API setup instead of using NodePort directly.

### Resources

For this local demo, I kept the resource values small so the app can run easily in kind while still showing the scheduling and failure behavior clearly.

In a real environment, I would start with meaningful memory requests, memory limits, and CPU requests after discussing the workload with the team that owns the service. From there, I would use runtime metrics to rightsize the values over time instead of guessing too much upfront.

I set a memory limit because memory cannot be shared or stretched the same way CPU can. If the service uses more memory than expected, I would rather have Kubernetes terminate the container clearly than let it create pressure on the node.

I did not set a CPU limit. For request-serving workloads, CPU limits can cause throttling and add latency during bursts. I prefer setting CPU requests for scheduling and autoscaling, then allowing the service to use more CPU when it is available on the node.

### Probes

The app has separate `/healthz` and `/readyz` endpoints as requested. I configured the liveness and readiness probes through the chart values so the paths, timing, and thresholds can be adjusted without changing the templates.

I kept these probes separate from `/predict` because prediction requests can become slow or heavy, and that should not automatically mean the pod needs to be restarted. Readiness is the safer place to react when the service should temporarily stop receiving traffic, while liveness is reserved for cases where the process itself is unhealthy.

### Config changes

The Deployment includes a checksum annotation based on the ConfigMap. This makes Kubernetes roll the pods when the app configuration changes, instead of leaving old pods running with stale environment values.

### Rolling updates and availability

The autoscaling config keeps a minimum of two replicas for the demo. Because of that, I set the rolling update strategy to `maxUnavailable: 0` and `maxSurge: 1` so Kubernetes can create a replacement pod before removing an old one during an update.

I also added a PodDisruptionBudget with `minAvailable: 1`. With two minimum replicas, this helps prevent voluntary disruptions from taking down all available pods at the same time.

I set `unhealthyPodEvictionPolicy: AlwaysAllow` so unhealthy pods do not block node drains or maintenance. For example, a crashlooping or unhealthy pod should not prevent the node from being drained.

### Autoscaling

The local HPA uses CPU utilization because it works with the standard Kubernetes metrics-server and is easy to reproduce in kind. I set `minReplicas: 2` so the app has a baseline level of availability before scaling up.

For a real inference service, I would prefer scaling on in-flight requests, since this app already exposes that metric through `/metrics`. That could be wired into HPA through Prometheus Adapter or handled with KEDA. I would treat p95/p99 latency as an SLO and alerting signal rather than the primary autoscaling metric.
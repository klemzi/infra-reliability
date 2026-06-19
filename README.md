# Infra Reliability Lab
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

Note: The `predict_*` metrics show up after `/predict` has been called at least once.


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



## Failure simulation and debugging

### Baseline test

Before applying the OOM profile, I ran the load test against the normal deployment to confirm the service was healthy.

```bash
./scripts/test.sh
```

Expected result: all requests return a response and the pod restart count stays the same.

```text
Iteration 1
{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 0, "memory_mb": 0}}
Iteration 2
{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 0, "memory_mb": 0}}
Iteration 3
{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 0, "memory_mb": 0}}
Iteration 4
{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 0, "memory_mb": 0}}
Iteration 5
{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 0, "memory_mb": 0}}
Load generation complete!
```

```text
clement@thatdevopsguy:~/Documents/GitHub/infra-reliability$ kubectl get pods -n stub-inference-app 
NAME                                  READY   STATUS    RESTARTS   AGE
stub-inference-app-85fb6848ff-mmlkm   1/1     Running   0          2m34s
stub-inference-app-85fb6848ff-r9mhm   1/1     Running   0          2m49s
```
I added an OOM failure profile to reproduce a memory related restart in the local cluster.

Apply the profile:

```bash
./scripts/oomprofile.sh
```

This profile sets:

- `LATENCY_MS=10000`
- `MEMORY_MB=30`

Each active `/predict` request holds about 30 MB of memory for around 10 seconds. When multiple requests overlap, the pod can cross its memory limit and restart with `OOMKilled`.

After applying the OOM profile, I ran the same load test again:

```bash
./scripts/test.sh
```
Some requests returned successfully, while others failed with `Empty reply from server`:

```text
clement@thatdevopsguy:~/Documents/GitHub/infra-reliability$ ./scripts/test.sh 

Iteration 1

Iteration 2
curl: (c5u2r)l :E m(p5t2y)  rEemppltyy  frreploym  fsreormv esre
rver

Iteration 3

Iteration 4
curl: (52) Empty reply from server
curl: (52) Empty reply from server

Iteration 5
{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 10000, "memory_mb": 30}}
Load generation complete!
```

That showed the connection was being closed while requests were still in flight. I then checked the pods and one of the pods had restarted:

```text
clement@thatdevopsguy:~/Documents/GitHub/infra-reliability$ kubectl get pods -n stub-inference-app 
NAME                               READY   STATUS    RESTARTS      AGE
stub-inference-app-6dcff49-g2kss   1/1     Running   0             3m14s
stub-inference-app-6dcff49-srmlp   1/1     Running   2 (92s ago)   3m14s
```
One useful command at this point is `kubectl describe pod` because it shows both the container’s last state and recent pod events. The last state helps confirm whether the container was terminated by an OOM kill, while the events can show other causes such as liveness or readiness probe failures.

```text
    Last State:     Terminated
      Reason:       OOMKilled
      Exit Code:    137
      Started:      Thu, 18 Jun 2026 23:22:52 -0600
      Finished:     Thu, 18 Jun 2026 23:22:58 -0600
    Ready:          True
    Restart Count:  2
```
The events section is also where I would look for other restart or removal causes. Probe failures usually show up as failed liveness or readiness checks, and node pressure evictions usually show up as eviction-related events.

In this case, the events did not show probe failures or node pressure eviction. They mainly showed the normal restart flow after the container failed:

```text
Events:
  Type     Reason     Age                    From               Message
  ----     ------     ----                   ----               -------
  Normal   Scheduled  5m16s                  default-scheduler  Successfully assigned stub-inference-app/stub-inference-app-6dcff49-srmlp to stub-inference-cluster-control-plane
  Warning  BackOff    3m26s (x3 over 3m34s)  kubelet            Back-off restarting failed container stub-inference-app in pod stub-inference-app-6dcff49-srmlp_stub-inference-app(9b629e29-f656-43a9-abb4-636c7713efe7)
  Normal   Pulled     3m23s (x3 over 5m16s)  kubelet            Container image "stub-inference-app:latest" already present on machine and can be accessed by the pod
  Normal   Created    3m23s (x3 over 5m16s)  kubelet            Container created
  Normal   Started    3m23s (x3 over 5m16s)  kubelet            Container started
```

### Stabilization and fix

To stabilize the service, I increased the memory request and memory limit in `values.deploy.yaml`. The restart happened because the container crossed its memory limit, so increasing only the request would not have fixed it.

I picked the new values based on what the failure profile was doing. Each active request uses about `30Mi`, and during the test there can be two overlapping requests at the same time. That means the pod can need around `60Mi` just for the simulated request memory.

I used `60Mi` as the baseline and applied a headroom factor:

```text
request = 60Mi x 1.5 = 90Mi
limit   = 60Mi x 2.0 = 120Mi
```

For the limit, I rounded up to a clean Kubernetes value:

```text
resources:
  limits:
    memory: 128Mi
  requests:
    cpu: 10m
    memory: 90Mi
```
That gives the pod enough room for the simulated workload while still keeping a memory cap in place.

After updating `values.deploy.yaml`, I applied the OOM profile again:

```bash
./scripts/oomprofile.sh
```

Then I ran the same load test again:

```bash
./scripts/test.sh
```

This time all the requests completed successfully:

```text
clement@thatdevopsguy:~/Documents/GitHub/infra-reliability$ ./scripts/test.sh 

Iteration 1

Iteration 2

Iteration 3

Iteration 4
{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 10000, "memory_mb": 30}}
Iteration 5
{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 10000, "memory_mb": 30}}{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 10000, "memory_mb": 30}}{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 10000, "memory_mb": 30}}{"status": "success", "message": {"prediction": "stubbed", "latency_ms": 10000, "memory_mb": 30}}
Load generation complete!
```

I also checked the pods after the test:

```text
clement@thatdevopsguy:~/Documents/GitHub/infra-reliability$ kubectl get pods -n stub-inference-app 
NAME                                 READY   STATUS    RESTARTS   AGE
stub-inference-app-695cbf9b7-5mbjf   1/1     Running   0          115s
stub-inference-app-695cbf9b7-7g8sn   1/1     Running   0          114s
```

That confirmed the updated memory request and limit were enough for the simulated overlapping workload.

# Alerting

To alert properly, I would start with SLOs instead of random thresholds. The SLO gives me a clear target to measure against, like how fast the service should be and how often requests should succeed. That way, alerts are tied to user impact instead of just firing on numbers that may not matter.

## SLOs

- Latency: 99% of successful `/predict` requests complete under 1 second over a rolling 30-day window.
- Availability: 99.9% of `/predict` requests complete successfully over a rolling 30-day window.

The app exposes `predict_latency_seconds` and `predict_requests_total` through `/metrics`.

## Application alerts

High p99 latency:

```text
histogram_quantile(0.99, sum(rate(predict_latency_seconds_bucket{status_code="200"}[5m])) by (le)) > 1
```

Latency budget check:

```text
sum(rate(predict_latency_seconds_bucket{le="1.0", status_code="200"}[1h]))
/
sum(rate(predict_latency_seconds_count{status_code="200"}[1h]))
< 0.99
```

This checks whether at least 99% of successful requests completed under the 1-second latency target over the last hour.

Elevated error rate:

```text
sum(rate(predict_requests_total{status_code=~"5.."}[5m]))
/
sum(rate(predict_requests_total[5m]))
> 0.01
```

## Kubernetes alerts

These require Kubernetes metrics from something like kube-state-metrics.

Pod restarts:

```text
increase(kube_pod_container_status_restarts_total{namespace="stub-inference-app"}[10m]) > 0
```

OOMKilled containers:

```text
kube_pod_container_status_last_terminated_reason{namespace="stub-inference-app", reason="OOMKilled"} == 1
and on (namespace, pod, container)
increase(kube_pod_container_status_restarts_total{namespace="stub-inference-app"}[10m]) > 0
```

These matter because when a process is killed mid-request, the application may not record a clean 5xx response. The client sees `Empty reply from server`, but the counters miss it. Relying only on request metrics is not enough for this failure mode.


## Incident postmortem

### Summary

During the OOM failure test, one `stub-inference-app` pod restarted while handling overlapping `/predict` requests. Some requests failed with `Empty reply from server`, and `kubectl describe pod` showed the container was terminated with `Reason: OOMKilled` and exit code `137`.

### Impact

The impact was limited to the local test environment. During the failure window, some `/predict` requests failed while the pod restarted. Kubernetes recovered the service automatically by restarting the container.

### Root Cause

The memory limit was too low for the simulated workload. The OOM profile made each active request hold about `30Mi` of memory for around 10 seconds. When two requests overlapped, the pod could need around `60Mi`, which was enough to cross the previous limit.

### Mitigation

I increased the memory request and limit in `values.deploy.yaml`. I used `60Mi` as the baseline, then applied a `1.5x` headroom factor for the request and a `2.0x` factor for the limit.

```text
resources:
  limits:
    memory: 128Mi
  requests:
    cpu: 10m
    memory: 90Mi
```

After applying the change, I ran the same load test again and confirmed both pods stayed running with `0` restarts.

### Prevention

To prevent this from recurring silently, I would alert on high p99 latency, elevated error rate, pod restarts, and OOMKilled containers. I would also track memory usage against requests and limits, review rollout history when memory spikes look unusual, and continue right-sizing the workload using real p95/p99 memory usage over time.

## What I would do with more time

With more time, I would focus less on adding more demo features and more on making the setup closer to something I would trust in a real environment.

- Scale the service using in-flight requests instead of CPU.
- Expose the service through an ingress controller or Gateway API instead of NodePort.
- Add dashboards for latency, errors, restarts, and memory usage.
- Run better load tests with more realistic traffic patterns.
- Add alert rules as code so alert behavior is versioned and reviewed.
- Add stricter pod security settings on top of the hardened image.
- Improve the demo scripts with better validation, cleaner output, and safer failure handling. The current `test.sh` works, but its output can get messy because requests run in parallel.

## Assumptions

- The project is meant to run as a local demo using kind.
- The `/predict` endpoint is a stub and does not run a real model.
- Metrics are exposed by the app through `/metrics`.
- The local HPA uses CPU because it works with metrics-server in kind.
- For restart and OOMKilled alerts, I assume kube-state-metrics would be available in a real cluster.
- NodePort is used only for the local demo. In a real environment, I would use ingress or Gateway API.
- The memory values are sized for this simulated workload, not for a real production model.





## Note

I built this for a coding challenge but kept it close to how I would approach a small real service. Containerize it, run it on Kubernetes, add metrics, and test how it behaves under failure.
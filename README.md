# KubeRoute Check

A Kubernetes troubleshooting lab for investigating why a Running pod may be unreachable through its Service. The Go CLI covers selector-based ClusterIP Services with one TCP port.

## Healthy lab

Run these commands from the repository root. The lab requires a working Docker engine, kind, kubectl, and make. Go is required for the diagnostic and its tests. GitHub CLI is optional for the lab.

On an Apple silicon Mac with native Homebrew, run `brew install kind` and verify with `kind version`. See the [official kind installation guide](https://kind.sigs.k8s.io/docs/user/quick-start/#installation) for the direct macOS arm64 binary and other installation options.

```sh
make lab-up
make lab-check
kubectl --kubeconfig .lab/kubeconfig --context kind-kuberoute-check \
  -n route-lab get endpointslices -l kubernetes.io/service-name=storefront -o wide
```

Verified HTTP response from the client pod (December 11, 2026):

```text
storefront ok
```

```text
Client pod → storefront Service DNS → ClusterIP:80 → ready storefront pod:8080
```

Cluster DNS returns the Service's ClusterIP. The cluster's Service forwarding sends TCP traffic on port 80 to a ready matching pod on port 8080. EndpointSlices show the backend addresses and their readiness. The HTTP request tests the path from this specific client pod. If the first request arrives before Service rules converge, try `make lab-check` again.

## Run the diagnostic

From the repository root, with the lab running:

```sh
go run ./cmd/kuberoute check --namespace route-lab --service storefront \
  --kubeconfig .lab/kubeconfig --context kind-kuberoute-check
```

The CLI uses kubectl to read the Service, pods matching its selector, and the EndpointSlices labeled for that Service. For other clusters, omitting the explicit kubeconfig and context uses the standard kubectl configuration. The CLI requires permission to get Services and list pods and EndpointSlices in the requested namespace.

The result reports observed state, a finding, and a verification command. Zero matched pods and no endpoints support a selector finding. When every matched pod is explicitly unready, one is Running, and the slices show no potentially ready endpoints, the evidence supports a readiness finding. A ready endpoint linked to a ready matching pod shows a backend is present. Use the client request to verify reachability.

The diagnostic supports selector-based ClusterIP Services with one TCP port and default readiness routing. It takes separate API snapshots, which may disagree while controllers reconcile. It can return insufficient evidence and cannot diagnose DNS, NetworkPolicy, or client-side failures. Access errors and unsupported Services exit with an error.

## Reproduce the scenarios

From a clean checkout with the prerequisites installed:

```sh
make lab-up
make test
make demo-verify
```

The verification script checks the healthy client response, introduces each fault separately, prints the client symptom, runs the CLI, and captures Service, pod, and EndpointSlice evidence with kubectl. It restores the healthy state and repeats the request after each fault.

For a step-by-step walkthrough, use `make demo-selector` or `make demo-readiness`, then run `make lab-check` and the diagnostic. Use `make demo-reset` followed by `make lab-check` before switching scenarios. The readiness fault removes the file the probe checks while leaving the HTTP server process running.

## Verified findings

These excerpts are from `make demo-verify` on December 11, 2026.

| Scenario | Client request | Kubernetes evidence | CLI finding |
|---|---|---|---|
| Healthy | `storefront ok` | One Running, ready pod and one ready endpoint | A ready matching backend is present. Client connectivity is unverified. |
| Selector mismatch | Connection refused | Zero matching pods and zero endpoints | Selector matches zero pods. The Service has no backends. |
| Running but unready | Connection refused | One matching Running pod with `Ready=False` and one unready endpoint | Matching pods are unready, including at least one Running pod. The Service has no ready backends. |

The client returned `storefront ok` after each reset.

## Benchmark

Run `make benchmark` against the healthy lab. Diagnosis plus independent verification took four operator-entered commands with manual kubectl and two with the CLI. Both workflows invoked kubectl four times. Seven timed trials per workflow per fault gave a median script runtime of 0.15 s for every group. [Method and raw data](docs/benchmark.md)

## Cleanup

Run `make lab-down` from the checkout that created the lab to delete the named `kuberoute-check` cluster. The lab uses an isolated, Git-ignored kubeconfig in `.lab/`.

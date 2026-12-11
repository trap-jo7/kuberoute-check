# Progress

## Stage 1

- **Ran in Codex** on macOS 15.7.7 arm64 in `/Users/johnsoliz`. No enclosing Git repository. Go 1.27.3, Git 2.39.5, GitHub CLI 2.103.3, Docker CLI 29.8.2, and kubectl v1.36.1 were available. `command -v kind` found no executable.
- **Confirmed on my Mac (user report)**. The user confirmed the Docker engine and GitHub login checks. The raw output and exact Docker server version were not supplied.

## Stage 2

- **Ran in Codex** from `/Users/johnsoliz`. `docker info --format '{{.ServerVersion}}'` returned a socket permission error. `gh api user --jq .login` could not reach api.github.com. `git init -b main` created a dedicated local repository in `/Users/johnsoliz/kuberoute-check`.
- **Proposed** from the Mac terminal in the repository directory. Install kind, run `make lab-up` and `make lab-check`, and record the HTTP response and EndpointSlice evidence. Verify the GitHub identity and check for the dedicated remote before creating or attaching it.
- **Ran in Codex** from the project root. Shell syntax, Make dry runs, YAML structure, selector and target port alignment, and the kubeconfig ignore rule passed. `make lab-down` with no project kubeconfig deleted nothing. `make lab-up` stopped at `kind: command not found`. `git remote -v` printed no remotes.
- **Ran in Codex** via the GitHub connector. The authenticated login was `trap-jo7`. Looking up `trap-jo7/kuberoute-check` returned HTTP 404. The connector has no repository creation command.
- **Proposed**. From the Mac terminal, verify the GitHub CLI login and create the dedicated repository as private during development. Verify `origin`. Publish the tested release in Stage 5.
- **Confirmed on my Mac** from the project root. Homebrew installed kind v0.33.0 for darwin/arm64. `make lab-up` created the `kuberoute-check` Docker-backed cluster with Kubernetes v1.37.0. The control plane initially reported ready after 21 seconds. The namespace and Deployment were created, Service ClusterIP allocation returned a backend RPC EOF, and the client pod lookup timed out. The HTTP baseline has not run.
- **Confirmed on my Mac**. The login guard matched `trap-jo7`, `gh repo create` created the private repository, and `git remote -v` showed the dedicated GitHub URL for both fetch and push.
- **Ran in Codex** from the project root. `command -v kind` and `git remote -v` confirmed the install and remote. The project-context `kubectl get --raw=/readyz` failed because the local API connection was denied by the environment.
- **Proposed**. Check API readiness from the Mac terminal, rerun `make lab-up` against the existing project cluster, and collect the HTTP response and EndpointSlice readiness.
- **Confirmed on my Mac**. The project-context `kubectl --request-timeout=10s get --raw=/readyz` returned `Unable to connect to the server: EOF`. The chained apply and HTTP check did not run.
- **Ran in Codex**. Docker status and log commands returned a socket permission error, and the readiness recheck hit the local network restriction.
- **Proposed**. Inspect the named node's Docker state, control-plane container list and kubelet logs before changing the lab.
- **Confirmed on my Mac** on November 25. `docker inspect` showed the named kind node running with `OOMKilled=false`. `crictl ps -a` showed API server and etcd containers exited. The kubelet journal showed repeated startup failures because `/var/lib/kubelet/config.yaml` was empty. The cause of the empty file is unknown.
- **Proposed**. Keep Docker Desktop running and recreate only the disposable named kind cluster with `make lab-down && make lab-up`, then verify the client HTTP response and EndpointSlice.
- **Confirmed on my Mac** on November 25. `make lab-down && make lab-up && make lab-check` recreated the Docker-backed Kubernetes v1.37.0 lab. The Deployment rolled out, the client became ready, and the client HTTP request returned `storefront ok`. Independent `kubectl get endpointslices` output showed one IPv4 endpoint at 10.244.0.5 on TCP 8080 with ready=true, serving=true, and terminating=false. Stage 2 complete.

## Stage 3

- **Ran in Codex** on the Mac with Go 1.27.3. Implemented the read-only diagnostic, guarded lab mutations, reset, and the `make demo-verify` runner. `make test`, `go vet ./...`, and shell syntax checks passed. Test fixtures cover the three expected scenarios, contradictory or incomplete snapshots, unsupported Services, and read errors.
- **Ran in Codex**. A live project-context API readiness check was denied by the local network sandbox. The live CLI invocation reported that it could not connect and exited without diagnosing a fault.
- **Proposed** from the Mac terminal. Run `make test && make demo-verify` against the existing cluster. Capture all three findings, two failed client requests, kubectl observations, and a successful client response after each reset.
- **Confirmed on my Mac** on December 11. `make test && make demo-verify` passed. Healthy evidence showed one Running/Ready pod and one ready EndpointSlice endpoint. Both injected faults produced connection refused after DNS resolved the Service ClusterIP. Selector mismatch showed zero matches and zero endpoints. Readiness failure showed one matching Running pod with Ready=False and one endpoint with ready=false. Both resets returned `storefront ok`. Stage 3 complete.

## Stage 4

- **Proposed**. The procedure in `docs/benchmark.md` specifies seven measurements per workflow and fault. The benchmark compares scripted diagnosis plus the same verification read on the existing lab.
- **Ran in Codex**. `sh -n lab/benchmark.sh`, `make test`, and `make -n benchmark` passed. `make benchmark` stopped at the read-only API readiness check with a local connection permission error. No faults were applied and no timings were collected.
- **Confirmed on my Mac** on December 11. John's `make benchmark` completed on macOS 27.2.1 arm64. All four groups had seven timed trials and a 0.15 s median script runtime. The documented command counts are four manual and two CLI, including independent verification. Stage 4 complete.

## Stage 5

- **Ran in Codex**. Recomputed all four medians from the raw CSV and added the verified examples, benchmark, traffic path, and cleanup instructions to the README.
- **Proposed**. Verify the candidate from a fresh checkout on the Mac, then push to the verified `trap-jo7/kuberoute-check` remote and confirm the published revision.
- **Ran in Codex**. A fresh local clone passed `make test`, `go vet ./...`, and shell syntax checks. `make lab-up` stopped when kind was denied access to the Docker socket. `git ls-remote origin` failed because this shell could not resolve github.com. Live fresh-checkout verification and publication remain pending.
- **Confirmed on my Mac** on December 11. A fresh clone of the release candidate passed `make lab-up && make test && make demo-verify` on a newly created kind cluster. The healthy request and both post-reset requests returned `storefront ok`. Both injected faults reproduced connection refused and the expected CLI diagnoses. The lab is owned by the fresh checkout.
- **Ran in Codex**. The GitHub connector confirmed the authenticated account `trap-jo7` and the empty private repository `trap-jo7/kuberoute-check`. Local origin fetch and push URLs match. Direct Git access still could not resolve github.com.

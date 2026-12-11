# Stage 4 benchmark procedure

Run `make benchmark` from the repository root in the Mac terminal with the named kind lab running. The runner operates on the project kubeconfig and changes only the demo resources. Run it without other lab commands in parallel.

For each fault, compare the following workflows after the fault settles:

| Workflow | Diagnosis | Shared verification | Operator commands | kubectl invocations |
|---|---|---|---|---|
| Manual kubectl | Get the Service selector, list matching pods, get the Service's EndpointSlices | Re-read the EndpointSlices independently | 4 | 4 |
| Go CLI | Run the prebuilt CLI with namespace and Service | Re-read the EndpointSlices independently | 2 | 4 |

The manual script models the four commands an operator would enter. Its selector extraction is specific to this lab's single `app` selector. An empty pod match and zero endpoints must support the selector diagnosis. One Running pod with Ready=False and one explicitly unready endpoint must support the readiness diagnosis. Both workflows must reproduce the expected diagnosis and pass the same independent verification read. The successful run also checks that the client reaches the Service after each fault reset.

The runner warms up both workflows once per fault, then times seven trials per workflow per fault, swapping which workflow goes first on alternating trials. Report the median wall-clock seconds and keep the raw trial rows. The timer includes shell startup, diagnosis, verification, subprocess startup, API reads, and scripted assertions. It excludes cluster startup, CLI build, warmups, fault setup, resets, and client checks. /usr/bin/time reports seconds at its displayed precision. The scripts run on John's Mac after John starts the benchmark. This measures script runtime. The command count measures commands entered by an operator and includes the verification command. Neither measure establishes human troubleshooting time or production savings.

## Results

**Confirmed on my Mac** on December 11, 2026. John ran `make benchmark` on Darwin arm64, macOS 27.2.1, Go 1.27.3, kubectl 1.36.1, and Kubernetes 1.37.0 in kind.

| Fault | Trials per workflow | Manual median | CLI median |
|---|---:|---:|---:|
| Selector mismatch | 7 | 0.15 s | 0.15 s |
| Running but unready | 7 | 0.15 s | 0.15 s |

The medians were equal at the reported precision. The CLI reduced operator-entered commands from four to two for diagnosis plus independent verification. Both workflows invoked kubectl four times. [Raw trials](benchmark-trials.csv)

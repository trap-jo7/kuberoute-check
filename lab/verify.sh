#!/bin/sh
set -eu

config="$PWD/.lab/kubeconfig"
context=kind-kuberoute-check

lab_kubectl() {
    kubectl --kubeconfig "$config" --context "$context" -n route-lab "$@"
}

inspect() {
    diagnosis=$(go run ./cmd/kuberoute check --namespace route-lab --service storefront \
        --kubeconfig "$config" --context "$context")
    printf '%s\n' "$diagnosis"
    printf '%s\n' "$diagnosis" | grep -Fq "$1"
    lab_kubectl get service storefront -o 'jsonpath=Service selector: {.spec.selector}{"\n"}'
    lab_kubectl get pods --show-labels
    lab_kubectl get endpointslices -l kubernetes.io/service-name=storefront -o yaml
}

expect_failed_request() {
    lab_kubectl exec client -- sh -c '
        attempt=0
        while [ "$attempt" -lt 5 ]; do
            if wget -T 5 -O- http://storefront.route-lab.svc.cluster.local/; then
                attempt=$((attempt + 1))
                sleep 1
            else
                printf "Client wget exit status: %s\n" "$?"
                exit 0
            fi
        done
        printf "Unexpected success reaching storefront\n" >&2
        exit 1'
}

expect_healthy_request() {
    body=$(sh lab/cluster.sh check)
    printf '%s\n' "$body"
    test "$body" = 'storefront ok'
}

trap 'sh lab/cluster.sh reset || printf "Lab reset failed. Run make demo-reset.\n" >&2' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM
sh lab/cluster.sh reset

printf '\n== Healthy ==\n'
expect_healthy_request
inspect 'Finding: A ready matching backend is present.'

printf '\n== Selector mismatch ==\n'
sh lab/cluster.sh selector
expect_failed_request
inspect 'Finding: Selector matches zero pods.'
sh lab/cluster.sh reset
expect_healthy_request

printf '\n== Running but unready ==\n'
sh lab/cluster.sh readiness
expect_failed_request
inspect 'Finding: Matching pods are unready'
sh lab/cluster.sh reset
expect_healthy_request
trap - EXIT

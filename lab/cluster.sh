#!/bin/sh
set -eu
umask 077

cluster=kuberoute-check
context=kind-kuberoute-check
config="$PWD/.lab/kubeconfig"
export KIND_EXPERIMENTAL_PROVIDER=docker

lab_kubectl() {
    kubectl --kubeconfig "$config" --context "$context" "$@"
}

check() {
    lab_kubectl -n route-lab exec client -- \
        wget -T 5 -qO- http://storefront.route-lab.svc.cluster.local/
}

demo_kubectl() {
    lab_kubectl -n route-lab "$@"
}

wait_for_backends() {
    expected=$1
    attempt=0
    while [ "$attempt" -lt 30 ]; do
        ready=$(demo_kubectl --request-timeout=5s get endpointslices \
            -l kubernetes.io/service-name=storefront \
            -o 'jsonpath={range .items[*].endpoints[*]}{.conditions.ready}{" "}{end}') || return 1
        case "$expected:$ready" in
            present:*true*) return 0 ;;
            absent:*true*) ;;
            absent:*) return 0 ;;
        esac
        attempt=$((attempt + 1))
        sleep 1
    done
    printf 'Timed out waiting for ready backends to be %s\n' "$expected" >&2
    return 1
}

reset() {
    demo_kubectl patch service storefront --type=json \
        -p '[{"op":"replace","path":"/spec/selector","value":{"app":"storefront"}}]' &&
    demo_kubectl exec deployment/storefront -- touch /tmp/ready &&
    demo_kubectl wait --for=condition=Ready pod -l app=storefront --timeout=30s &&
    wait_for_backends present
}

case "${1:-}" in
    up)
        mkdir -p .lab
        clusters=$(kind get clusters)
        if ! printf '%s\n' "$clusters" | grep -Fxq "$cluster"; then
            kind create cluster --name "$cluster" --kubeconfig "$config" --wait 120s
        fi
        if [ ! -s "$config" ]; then
            printf '%s\n' "Missing project kubeconfig. Check which checkout owns $cluster." >&2
            exit 1
        fi
        lab_kubectl apply -f lab/healthy.yaml
        lab_kubectl -n route-lab rollout status deployment/storefront --timeout=120s
        lab_kubectl -n route-lab wait --for=condition=Ready pod/client --timeout=120s
        ;;
    check)
        check
        ;;
    selector)
        demo_kubectl patch service storefront --type=json \
            -p '[{"op":"replace","path":"/spec/selector","value":{"app":"storefront-mismatch"}}]'
        wait_for_backends absent
        ;;
    readiness)
        demo_kubectl exec deployment/storefront -- rm -f /tmp/ready
        demo_kubectl wait --for=condition=Ready=false pod -l app=storefront --timeout=30s
        wait_for_backends absent
        ;;
    reset)
        reset
        ;;
    down)
        if [ ! -s "$config" ]; then
            printf '%s\n' "No project kubeconfig. No cluster deleted."
            exit 0
        fi
        kind delete cluster --name "$cluster" --kubeconfig "$config"
        rm -f "$config"
        ;;
    *)
        printf '%s\n' "Usage: sh lab/cluster.sh up|check|selector|readiness|reset|down" >&2
        exit 2
        ;;
esac

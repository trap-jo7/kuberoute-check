#!/bin/sh
set -eu
export LC_ALL=C

root=$PWD
config="$root/.lab/kubeconfig"
context=kind-kuberoute-check

kube() {
    kubectl --kubeconfig "$config" --context "$context" --namespace route-lab \
        --request-timeout=8s "$@"
}

slice_state() {
    kube get endpointslices -l kubernetes.io/service-name=storefront \
        -o 'jsonpath={range .items[*].endpoints[*]}[{.conditions.ready}]{end}'
}

assert_equal() {
    if [ "$1" != "$2" ]; then
        printf 'Expected [%s], got [%s]\n' "$2" "$1" >&2
        exit 1
    fi
}

case "${1:-}" in
    trial)
        case "$3" in
            selector)
                expected_pods=''
                expected_slices=''
                finding='Finding: Selector matches zero pods.'
                ;;
            readiness)
                expected_pods='Running:False'
                expected_slices='[false]'
                finding='Finding: Matching pods are unready'
                ;;
            *) exit 2 ;;
        esac

        case "$2" in
            manual)
                app=$(kube get service storefront -o 'jsonpath={.spec.selector.app}')
                test -n "$app"
                pods=$(kube get pods -l "app=$app" \
                    -o 'jsonpath={range .items[*]}{.status.phase}:{.status.conditions[?(@.type=="Ready")].status}{end}')
                endpoints=$(slice_state)
                assert_equal "$pods" "$expected_pods"
                assert_equal "$endpoints" "$expected_slices"
                ;;
            cli)
                diagnosis=$("$4" check --namespace route-lab --service storefront \
                    --kubeconfig "$config" --context "$context")
                if ! printf '%s\n' "$diagnosis" | grep -Fq "$finding"; then
                    printf '%s\n' "$diagnosis" >&2
                    exit 1
                fi
                ;;
            *) exit 2 ;;
        esac

        verification=$(slice_state)
        assert_equal "$verification" "$expected_slices"
        exit 0
        ;;
    '') ;;
    *) exit 2 ;;
esac

kube get --raw=/readyz >/dev/null
run_dir=$(mktemp -d "$root/.lab/benchmark.XXXXXX")
binary="$run_dir/kuberoute"
go build -o "$binary" ./cmd/kuberoute

trap 'sh lab/cluster.sh reset >&2 || printf "Lab reset failed. Run make demo-reset.\n" >&2' EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

healthy() {
    body=$(sh lab/cluster.sh check)
    assert_equal "$body" 'storefront ok'
}

measure() {
    if ! /usr/bin/time -p sh lab/benchmark.sh trial "$1" "$fault" "$binary" \
        2>"$run_dir/time.txt"; then
        cat "$run_dir/time.txt" >&2
        return 1
    fi
    seconds=$(awk '$1 == "real" { print $2 }' "$run_dir/time.txt")
    test -n "$seconds"
    printf '%s,%s,%s,%s\n' "$fault" "$1" "$trial" "$seconds" >>"$run_dir/trials.csv"
}

uname -sm
sw_vers -productVersion
go version
kubectl version --kubeconfig "$config" --context "$context"
printf 'fault,workflow,trial,seconds\n' >"$run_dir/trials.csv"
sh lab/cluster.sh reset >&2
healthy

for fault in selector readiness; do
    printf 'Measuring %s fault\n' "$fault" >&2
    sh lab/cluster.sh "$fault" >&2
    sh lab/benchmark.sh trial manual "$fault" "$binary"
    sh lab/benchmark.sh trial cli "$fault" "$binary"
    trial=1
    while [ "$trial" -le 7 ]; do
        if [ $((trial % 2)) -eq 1 ]; then
            measure manual
            measure cli
        else
            measure cli
            measure manual
        fi
        trial=$((trial + 1))
    done
    sh lab/cluster.sh reset >&2
    healthy
done

trap - EXIT
printf '\nRaw trials\n'
cat "$run_dir/trials.csv"
printf '\nMedian script runtime\n'
for fault in selector readiness; do
    for workflow in manual cli; do
        awk -F, -v fault="$fault" -v workflow="$workflow" \
            '$1 == fault && $2 == workflow { print $4 }' "$run_dir/trials.csv" |
            sort -n |
            awk -v fault="$fault" -v workflow="$workflow" \
                'NR == 4 { printf "%s %s: %s s (7 trials)\n", fault, workflow, $1 }'
    done
done
printf '\nRaw CSV saved at %s\n' "$run_dir/trials.csv"

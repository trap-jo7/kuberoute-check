package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestDiagnose(t *testing.T) {
	const svc = `{"spec":{"type":"ClusterIP","clusterIP":"10.96.0.5","selector":{"app":"storefront"},"ports":[{"name":"http","protocol":"TCP","port":80}]}}`
	const readyPod = `{"items":[{"metadata":{"name":"storefront-1","uid":"pod-1"},"status":{"phase":"Running","conditions":[{"type":"Ready","status":"True"}]}}]}`
	const unreadyPod = `{"items":[{"metadata":{"name":"storefront-1","uid":"pod-1"},"status":{"phase":"Running","conditions":[{"type":"Ready","status":"False"}]}}]}`
	const readySlice = `{"items":[{"ports":[{"name":"http","protocol":"TCP","port":8080}],"endpoints":[{"addresses":["10.244.0.5"],"conditions":{"ready":true},"targetRef":{"kind":"Pod","uid":"pod-1"}}]}]}`
	const empty = `{"items":[]}`

	for _, test := range []struct {
		name, service, pods, slices, finding string
		readError                            error
	}{
		{name: "healthy", service: svc, pods: readyPod, slices: readySlice, finding: "A ready matching backend is present."},
		{name: "selector mismatch", service: svc, pods: empty, slices: empty, finding: "Selector matches zero pods."},
		{name: "running but unready", service: svc, pods: unreadyPod, slices: strings.Replace(readySlice, "true", "false", 1), finding: "Matching pods are unready"},
		{name: "ready pod without endpoint", service: svc, pods: readyPod, slices: empty, finding: "Insufficient evidence"},
		{name: "wrong endpoint port name", service: svc, pods: readyPod, slices: strings.Replace(readySlice, "http", "other", 1), finding: "Insufficient evidence"},
		{name: "stale endpoint", service: svc, pods: empty, slices: readySlice, finding: "Insufficient evidence"},
		{name: "unready pod with inconsistent slice", service: svc, pods: unreadyPod, slices: readySlice, finding: "Insufficient evidence"},
		{name: "unknown endpoint condition", service: svc, pods: unreadyPod, slices: strings.Replace(readySlice, `"ready":true`, `"ready":null`, 1), finding: "Insufficient evidence"},
		{name: "unsupported Service", service: strings.Replace(svc, "ClusterIP", "NodePort", 1)},
		{name: "missing Service", readError: errors.New("resource not found")},
		{name: "forbidden slices", service: svc, pods: readyPod, readError: errors.New("permission denied")},
	} {
		t.Run(test.name, func(t *testing.T) {
			var out bytes.Buffer
			err := diagnose(&out, func(target any, args ...string) error {
				var body string
				switch args[0] {
				case "service":
					body = test.service
				case "pods":
					body = test.pods
				case "endpointslices":
					body = test.slices
				default:
					t.Fatalf("unexpected kubectl resource %q", args[0])
				}
				if body == "" && test.readError != nil {
					return test.readError
				}
				return json.Unmarshal([]byte(body), target)
			}, "storefront", "kubectl -n route-lab")
			if test.finding == "" {
				if err == nil || out.Len() != 0 {
					t.Fatalf("expected error without diagnosis, got %v and %q", err, out.String())
				}
				if test.readError != nil && !errors.Is(err, test.readError) {
					t.Fatalf("expected %v, got %v", test.readError, err)
				}
				return
			}
			if err != nil || !strings.Contains(out.String(), "Finding: "+test.finding) || !strings.Contains(out.String(), "Verify: kubectl") {
				t.Fatalf("expected finding %q and a verification command, got %v and %q", test.finding, err, out.String())
			}
		})
	}
}

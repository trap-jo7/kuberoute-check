package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"
)

type metadata struct {
	Name string
	UID  string
}

type service struct {
	Spec struct {
		Type, ClusterIP          string
		Selector                 map[string]string
		PublishNotReadyAddresses bool
		Ports                    []struct {
			Name, Protocol string
			Port           int
		}
	}
}

type pod struct {
	Metadata metadata
	Status   struct {
		Phase      string
		Conditions []struct{ Type, Status string }
	}
}

func (p pod) readiness() string {
	for _, condition := range p.Status.Conditions {
		if condition.Type == "Ready" {
			return condition.Status
		}
	}
	return "Unknown"
}

type endpointSlice struct {
	Ports []struct {
		Name, Protocol string
		Port           int
	}
	Endpoints []struct {
		Addresses  []string
		Conditions struct{ Ready, Terminating *bool }
		TargetRef  struct{ Kind, UID string }
	}
}

type list[T any] struct{ Items []T }

type evidence struct {
	pods     []pod
	slices   []endpointSlice
	portName string
}

func (e evidence) backendCounts() (total, readyMatching int) {
	readyPods := make(map[string]bool)
	for _, p := range e.pods {
		if p.Metadata.UID != "" && p.readiness() == "True" {
			readyPods[p.Metadata.UID] = true
		}
	}
	for _, slice := range e.slices {
		hasPort := false
		for _, port := range slice.Ports {
			if port.Name == e.portName && port.Protocol == "TCP" && port.Port > 0 {
				hasPort = true
				break
			}
		}
		for _, endpoint := range slice.Endpoints {
			total++
			if hasPort && endpoint.Conditions.Ready != nil && *endpoint.Conditions.Ready &&
				(endpoint.Conditions.Terminating == nil || !*endpoint.Conditions.Terminating) &&
				len(endpoint.Addresses) > 0 && endpoint.TargetRef.Kind == "Pod" &&
				readyPods[endpoint.TargetRef.UID] {
				readyMatching++
			}
		}
	}
	return
}

func (e evidence) finding(total, readyMatching int) string {
	if len(e.pods) == 0 && total == 0 {
		return "Selector matches zero pods. The Service has no backends."
	}
	if readyMatching > 0 {
		return "A ready matching backend is present. Client connectivity is unverified."
	}
	if len(e.pods) > 0 {
		allUnready := true
		running := false
		for _, p := range e.pods {
			allUnready = allUnready && p.readiness() == "False"
			running = running || p.Status.Phase == "Running"
		}
		if allUnready && running && !e.hasPotentiallyReadyEndpoint() {
			return "Matching pods are unready, including at least one Running pod. The Service has no ready backends."
		}
	}
	return "Insufficient evidence to explain Service reachability."
}

func (e evidence) hasPotentiallyReadyEndpoint() bool {
	for _, slice := range e.slices {
		for _, endpoint := range slice.Endpoints {
			if endpoint.Conditions.Ready == nil || *endpoint.Conditions.Ready {
				return true
			}
		}
	}
	return false
}

func selectorString(selector map[string]string) string {
	labels := make([]string, 0, len(selector))
	for key, value := range selector {
		labels = append(labels, key+"="+value)
	}
	sort.Strings(labels)
	return strings.Join(labels, ",")
}

type readResource func(target any, args ...string) error

func diagnose(out io.Writer, read readResource, name, verify string) error {
	var svc service
	if err := read(&svc, "service", name); err != nil {
		return err
	}
	if svc.Spec.Type != "ClusterIP" || svc.Spec.ClusterIP == "" || svc.Spec.ClusterIP == "None" ||
		len(svc.Spec.Selector) == 0 || len(svc.Spec.Ports) != 1 ||
		svc.Spec.Ports[0].Protocol != "TCP" || svc.Spec.PublishNotReadyAddresses {
		return errors.New("unsupported Service: expected a selector-based ClusterIP with one TCP port and default readiness routing")
	}
	selector := selectorString(svc.Spec.Selector)
	var pods list[pod]
	if err := read(&pods, "pods", "-l", selector); err != nil {
		return err
	}
	var slices list[endpointSlice]
	label := "kubernetes.io/service-name=" + name
	if err := read(&slices, "endpointslices", "-l", label); err != nil {
		return err
	}

	e := evidence{pods: pods.Items, slices: slices.Items, portName: svc.Spec.Ports[0].Name}
	total, ready := e.backendCounts()
	fmt.Fprintf(out, "Observed Service %s with ClusterIP %s, TCP port %d\n", name, svc.Spec.ClusterIP, svc.Spec.Ports[0].Port)
	fmt.Fprintf(out, "Selector %s matched %d pod(s)\n", selector, len(pods.Items))
	for _, p := range pods.Items {
		fmt.Fprintf(out, "  %s phase=%s Ready=%s\n", p.Metadata.Name, p.Status.Phase, p.readiness())
	}
	fmt.Fprintf(out, "EndpointSlices %d, endpoints %d, ready endpoints for ready matching pods %d\n", len(slices.Items), total, ready)
	fmt.Fprintln(out, "Finding:", e.finding(total, ready))
	if len(pods.Items) == 0 {
		fmt.Fprintln(out, "Verify:", verify+" get pods --show-labels")
	} else {
		fmt.Fprintln(out, "Verify:", verify+" get endpointslices -l "+label+" -o yaml")
	}
	return nil
}

var dnsName = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]{0,61}[a-z0-9])?$`)

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "'\\''") + "'"
}

func run(args []string, out, stderr io.Writer) error {
	const usage = "Usage: kuberoute check --namespace NAME --service NAME [--kubeconfig PATH] [--context NAME]"
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		fmt.Fprintln(out, usage)
		return nil
	}
	if len(args) == 0 || args[0] != "check" {
		return errors.New(usage)
	}
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprintln(stderr, usage) }
	namespace := flags.String("namespace", "", "Service namespace")
	name := flags.String("service", "", "Service name")
	config := flags.String("kubeconfig", "", "Path to kubeconfig")
	kubeContext := flags.String("context", "", "Kubernetes context")
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 0 || !dnsName.MatchString(*namespace) || !dnsName.MatchString(*name) {
		return errors.New(usage)
	}

	kubeArgs := []string{"--namespace=" + *namespace}
	if *config != "" {
		kubeArgs = append(kubeArgs, "--kubeconfig="+*config)
	}
	if *kubeContext != "" {
		kubeArgs = append(kubeArgs, "--context="+*kubeContext)
	}
	verify := "kubectl"
	for _, arg := range kubeArgs {
		verify += " " + shellQuote(arg)
	}
	read := func(target any, resourceArgs ...string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		args := append([]string{}, kubeArgs...)
		args = append(args, "--request-timeout=8s", "get", "-o", "json")
		args = append(args, resourceArgs...)
		raw, err := exec.CommandContext(ctx, "kubectl", args...).Output()
		if ctx.Err() != nil {
			return fmt.Errorf("reading %s: kubectl timed out", strings.Join(resourceArgs, " "))
		}
		if err != nil {
			var failed *exec.ExitError
			if errors.As(err, &failed) {
				message := strings.ToLower(string(failed.Stderr))
				reason := "kubectl request failed; verify cluster access with kubectl"
				switch {
				case strings.Contains(message, "forbidden"):
					reason = "permission denied (Forbidden)"
				case strings.Contains(message, "unauthorized"):
					reason = "authentication failed (Unauthorized)"
				case strings.Contains(message, "notfound"):
					reason = "resource not found"
				case strings.Contains(message, "unable to connect"), strings.Contains(message, "connection refused"):
					reason = "could not connect to the Kubernetes API"
				}
				return fmt.Errorf("reading %s: %s", strings.Join(resourceArgs, " "), reason)
			}
			return err
		}
		return json.Unmarshal(raw, target)
	}
	return diagnose(out, read, *name, verify)
}

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "kuberoute:", err)
		os.Exit(1)
	}
}

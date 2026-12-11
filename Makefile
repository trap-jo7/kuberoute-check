.PHONY: lab-up lab-check lab-down

lab-up:
	@sh lab/cluster.sh up

lab-check:
	@sh lab/cluster.sh check

lab-down:
	@sh lab/cluster.sh down

.PHONY: demo-selector demo-readiness demo-reset demo-verify test

demo-selector:
	@sh lab/cluster.sh selector

demo-readiness:
	@sh lab/cluster.sh readiness

demo-reset:
	@sh lab/cluster.sh reset

demo-verify:
	@sh lab/verify.sh

test:
	go test ./...

.PHONY: benchmark
benchmark:
	@sh lab/benchmark.sh

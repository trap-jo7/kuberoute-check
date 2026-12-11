# Known issues

## Open

### KI-001: Codex shell cannot reach Docker or GitHub (blocks live verification)

Observed behavior: Docker socket access is denied and GitHub CLI cannot connect to api.github.com.

How to reproduce: Run `docker info --format '{{.ServerVersion}}'` and `gh api user --jq .login` from the Codex shell.

Impact: Live lab checks need the Mac terminal. The GitHub connector can verify account metadata when direct CLI access is blocked.

## Gotchas

## Workarounds

## Resolved

### KI-002: First lab apply interrupted by API errors

Fix: Recreated only the disposable kind cluster. The old node was running, but the API server and etcd had exited, and the kubelet could not load its empty configuration file. The cause of the empty file remains unknown.

Verification: On November 25 the recreated cluster applied all manifests, the client request returned `storefront ok`, and an EndpointSlice showed one ready, serving, non-terminating TCP backend on port 8080.

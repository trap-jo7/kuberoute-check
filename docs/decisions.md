# Decisions

- Use kind with Docker Desktop. Docker is already installed on the Mac and a local cluster avoids requiring cloud credentials.
- Keep a separate kubeconfig and pass the named kind context explicitly for each kubectl call. This avoids relying on the user's active context.
- Run the HTTP request from a separate pod using Service DNS. A port-forward would exercise a different path.
- Use BusyBox for both roles. The server's readiness probe checks a file so a later lab can change readiness while the HTTP process continues.
- Use kubectl JSON reads from Go for the first diagnostic. This reuses kubectl authentication and keeps the Go module dependency-free. Direct client-go access would remove the kubectl subprocess but add dependencies and client configuration code.
- Require consistent, explicit evidence before diagnosing. The reads are separate snapshots, and an endpoint with unknown readiness or conflicting observations leaves the cause uncertain.

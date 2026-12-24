# Security

## Reporting a vulnerability

Use [private vulnerability reporting](https://github.com/kyleseneker/arrchitect/security/advisories/new)
rather than opening a public issue.

This is a side project with one maintainer, so there is no response SLA.
Reports are acknowledged as soon as possible.

## Supported versions

The latest release only. There are no backport branches.

## What this operator has access to

- **Secret access follows the watched namespaces.** By default the operator
  can read Secrets cluster-wide. Set `watchNamespace` to one namespace or a
  comma-separated list. It watches Secret metadata and reads values when a
  resource needs them. It keeps values in memory to redact messages.
- **Restrict who can edit Arrchitect resources.** A writer can choose both a
  Secret in the namespace and the app URL that receives its credentials.
  Review [RBAC and network access](docs/install.md#permissions-and-networking).
  [Export](docs/export.md) includes a plaintext Secret by default. Keep it
  out of Git and CI logs.
- **Pruning and cleanup can delete app configuration.** App resources default
  to `Orphan`. Separate indexers and download clients default to `Delete`.
  Renaming one can remove the previous item even with `Orphan`. A replacement
  with the same name at the same address can match a previous ownership
  record. [Check ownership](docs/guide.md#prune) before allowing cleanup.
- **`insecureSkipVerify` turns off certificate checks** for that app's
  connection. Use it only on a network you trust, and prefer `caSecretRef` with
  your own CA.
- **Metrics are authenticated.** The `:8443/metrics` endpoint requires a
  TokenReview-validated bearer token, served over HTTPS with a self-signed cert.
  Resource names appear in `arrchitect_resource_ready` labels.

Credentials are never written to resource specs or status. A status message
carries the reason an app gives for refusing a change, with every Secret value
the operator has read removed from it. The operator won't connect to loopback,
link-local or cloud metadata addresses, and it won't follow a redirect to
another host. If you find a credential leaking into a log line or a status
message, report it privately.

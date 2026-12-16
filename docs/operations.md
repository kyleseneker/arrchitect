# Troubleshooting and Monitoring

<a id="running-the-operator"></a>Start with the resource that owns the failing setting. A ready operator
pod only tells you that it could load your resources. A download client can
fail while its parent Sonarr resource is ready.

```bash
kubectl -n media get arrchitect
kubectl -n media describe sonarrdownloadclient/sonarr-qbittorrent
kubectl -n arrchitect logs deployment/arrchitect --since=10m
```

When the app accepts a write, the operator logs the operation, resource,
generation and any safe changed paths. It also records a short
`AppConfigurationChanged` Kubernetes Event. Neither includes before/after
values or sensitive paths. The Event lists only a few paths; see the logs for
all reported paths. In the logs, `detailsOmitted` means some details were
withheld or unavailable. An accepted write is not proof that the app kept the
change. An item already absent during cleanup is not reported as a mutation.
Observe mode never emits mutation events.

## Troubleshooting

### Operator Pod Isn't Ready

Before it starts any controller, the operator loads every Arrchitect
resource it watches. If it can't read one of them, that pod reconciles
nothing.

1. Find the pod that isn't ready and read its own logs. During an upgrade,
   `kubectl logs deployment/arrchitect` shows the previous pod's instead.

    ```bash
    kubectl -n arrchitect get pods
    kubectl -n arrchitect logs <pod> --since=10m | grep "Failed to watch"
    ```

2. The error names the kind and the reason:
    - For a field with the wrong type, list that kind with
      `kubectl get <kind> -A -o yaml` and correct the stored value. A
      field's type can change between releases.
    - For `forbidden`, restore the operator's
      [permissions](install.md#permissions-and-networking).

The pod becomes ready on its own once the resources load. During an
upgrade, the previous pod keeps reconciling until then.

### No Resource or No Status

1. Run `kubectl api-resources --api-group=arrchitect.dev`. If a kind is
   missing, check the chart's `apps` and `crds.enabled` values.
2. Check `kubectl -n arrchitect get deployment arrchitect`. Confirm that
   `watchNamespace` includes the namespace of the resource. An old CRD
   can still exist after its controller has been disabled.
3. Compare `metadata.generation` with `status.observedGeneration`. If the
   status is missing or stale, check the operator logs for RBAC errors and
   failed reads or status writes. See [installation permissions](install.md#permissions-and-networking).

### Ready Is False

Read the message on the `Ready` condition. It names the failing item or
section. Events summarize transitions and can be less specific.

| Reason | What to check |
| --- | --- |
| `AppUnreachable` | Check the Service, endpoints, DNS and NetworkPolicies. The app may also be returning 502, 503 or 504 while starting. |
| `Unauthorized` | Check the credentials and API key permissions. For qBittorrent, also check that the URL uses its own Web UI port. |
| `SecretNotFound` | Check both the Secret name and the exact key in the resource's namespace. `kubectl -n media describe secret sonarr-credentials` lists key names and sizes. |
| `ReferenceNotFound` | Check the target resource in the same namespace. For a profile, tag or library, check that the named item exists inside the app. |
| `InvalidConfig` | Check the named field, app version, URL, TLS settings and enabled controllers. If an item name is ambiguous, resolve the duplicate in the app. |
| `NameConflict` | Two resources claim the same indexer or download client. The older resource controls it. Remove the one you don't want. The item stays in the app, and the other resource takes it over. |
| `SyncFailed` | Read each error in the message. The app may have rejected a write, several failures may have different causes, or the operator may have failed to read from Kubernetes. |

If you need the full app error, temporarily set the chart's `logLevel` to
`debug`. Check logs and manifests for sensitive data before sharing them.
[Report credential exposure privately](https://github.com/kyleseneker/arrchitect/security/advisories/new).

### Ready Is True but Settings Differ

- `Observed` means the comparison completed. Check [`Drifted`](guide.md#observe-mode).
  The operator only corrects changes in `Enforce`.
- `Synced` means the pass completed. Inspect the stored spec and the live
  app. An API may accept a field and then ignore it. After an upgrade,
  check for [renamed or removed fields](lifecycle.md#upgrading).
- If a setting keeps changing back, look for [overlapping owners](other-tools.md#finding-overlaps).
  Check the app's own logs for rejected settings, too.

### Request Another Pass

Changing an annotation requests a reconcile. Use the resource that failed.
This can cause writes if it enforces its spec.

```bash
kubectl -n media annotate sonarr/sonarr \
  arrchitect.dev/reconcile-requested-at="$(date +%s)" --overwrite
kubectl -n media get sonarr sonarr --watch
```

## Retries

| Reason | Next try |
| --- | --- |
| `AppUnreachable` | After 30 seconds, doubling with each failure in a row, up to 10 minutes |
| `SyncFailed` from reading a Secret or a resource named by `appRef` | The same exponential backoff as `AppUnreachable` |
| `SecretNotFound`, or `ReferenceNotFound` for a resource | When the Secret or resource appears, or after the interval |
| `ReferenceNotFound` for an item in the app | After the interval |
| `Unauthorized`, `InvalidConfig` | When the resource or a Secret it uses changes, or after the interval |
| `NameConflict`, any other `SyncFailed` | After the interval |

Set `spec.reconcile.intervalSeconds` on the app resource. Its indexers and
download clients inherit that interval. The default is five minutes. After
a successful pass, the operator adds up to 10% at random to spread out the
next checks. Editing the resource or a Secret it uses can trigger an
earlier pass.

A failed login normally waits for the interval. A short interval can
trigger a lockout sooner, especially if several resources use the same login.

A failure to read the resource itself, or the app resource an indexer or
download client belongs to, backs off without changing its status. A retry
that backs off counts in `controller_runtime_reconcile_errors_total`.

## Metrics

By default the operator serves metrics over HTTPS on port 8443 at
`/metrics`. The chart creates an `<release>-metrics-reader` ClusterRole.
The scraper needs a bearer token and permission to get the non-resource
URL `/metrics`. Bind the role to the Prometheus ServiceAccount if it doesn't
already have access.

With the Prometheus Operator CRDs installed, merge the following into
your [Helm values](install.md). Check that Prometheus selects both
objects in the operator namespace. Add labels under each object's `labels`
value if your selectors require them.

```yaml
metrics:
  enabled: true
  serviceMonitor:
    enabled: true
  prometheusRule:
    enabled: true
```

| Metric | What it measures |
| --- | --- |
| `arrchitect_resource_ready` | 1 for `Ready=True`, 0 for a failed pass |
| `arrchitect_drift_corrected_total` | Correction attempts, including writes that fail |
| `arrchitect_drift_observed_total` | Differences found without writing in Observe mode |
| `arrchitect_resources_pruned_total` | Items removed by pruning or cleanup |
| `arrchitect_managed_resources` | Items tracked as created, by resource and type |
| `arrchitect_app_api_request_duration_seconds` | Request latency by app |
| `arrchitect_app_api_errors_total` | Failed app requests |

Prometheus usually labels the scrape target's namespace as `namespace`
and the resource's as `exported_namespace`. Set
`metrics.serviceMonitor.honorLabels: true` to preserve the resource label
if your Prometheus configuration permits it.

## Alerting

| Alert | When it fires | First check |
| --- | --- | --- |
| `ArrchitectResourceNotReady` | `Ready=False` for 15 minutes | Describe the named resource. Observe drift alone keeps it ready. |
| `ArrchitectDriftNeverSettles` | More than six correction attempts for the same app, type and item name in a rolling two-hour window, sustained for 30 minutes | Check failed writes and other tools managing the same field. Names can overlap across instances. |
| `ArrchitectDown` | No successful scrape for 10 minutes, with the ServiceMonitor enabled | Check the Deployment, Prometheus targets, selectors and scraper permissions. |

## Tuning

If reconciles fall behind, check `controller_runtime_reconcile_time_seconds`,
`workqueue_depth` and `workqueue_longest_running_processor_seconds` before
raising concurrency.

| Chart value | Default | What it does |
| --- | --- | --- |
| `maxConcurrentReconciles` | `2` | How many resources of one kind reconcile at once. Raise it when one slow app holds up others of the same kind. |
| `reconcileTimeout` | `10m` | How long one reconcile may run before it's cancelled. |
| `watchNamespace` | every namespace | Limits resource and Secret access to the specified namespaces. |

`spec.reconcile.intervalSeconds` on each resource sets how often it's
compared with its app.

## Health in Argo CD and Flux

Check the resource's generation and conditions before treating a sync as
healthy. [Order the first sync](gitops.md#order-the-first-sync) so the
operator and Secrets are ready before the app resources.

| Tool | Health check |
|------|--------------|
| <a id="argo-cd"></a>[Argo CD](gitops.md#argo-cd) | Add a resource customization for all Arrchitect kinds. |
| <a id="flux"></a>[Flux](gitops.md#flux) | Use the standard conditions or add an expression to fail immediately on a refused sync. |
| <a id="kubectl"></a>[kubectl](gitops.md#kubectl) | Wait for readiness and verify the generation, reason and drift result. |

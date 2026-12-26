# Argo CD and Flux

Use the same manifests you would apply with kubectl. Keep the operator
and the app configuration in separate syncs so the CRDs are served before
your GitOps controller tries to apply the resources.

## Order the First Sync

1. Install the [chart](install.md) at a pinned version. Create the watched
   namespaces before the chart creates RoleBindings in them.
2. Deploy the apps, prepare the directories and provision Secrets. Keep the
   plaintext Secret from [export](export.md) out of Git.
3. Apply the app resources and their clients and indexers. Use `Observe`
   when adopting existing settings. An `appRef` can wait for a missing
   target, but the target's controller must be enabled.
4. Check the conditions on each resource. Review differences in Observe
   before committing the change to `Enforce`.

A healthy GitOps sync can still report drift inside the app. `Ready`
tracks completion of the requested action. `Drifted` is a separate result
of a successful comparison.

## Argo CD

Argo CD has no built-in health check for `arrchitect.dev`. Merge this
fragment into `argocd-cm`, preserving any existing customizations. Wildcards
work in `resource.customizations`. This check reports Progressing while
waiting on dependencies or a newer generation, and Degraded for stalled
resources or failed syncs.

```yaml
data:
  resource.customizations: |
    arrchitect.dev/*:
      health.lua: |
        local hs = {status = "Progressing", message = "Waiting for the operator"}
        if obj.status == nil or obj.status.conditions == nil then return hs end
        if obj.status.observedGeneration ~= obj.metadata.generation then return hs end
        local ready, stalled
        for _, c in ipairs(obj.status.conditions) do
          if c.type == "Ready" then ready = c end
          if c.type == "Stalled" and c.status == "True" then stalled = c end
        end
        if ready == nil then return hs end
        if ready.status == "True" then return {status = "Healthy", message = ready.message} end
        if stalled ~= nil then return {status = "Degraded", message = stalled.reason .. ": " .. stalled.message} end
        local passing = {AppUnreachable = true, SecretNotFound = true, ReferenceNotFound = true}
        if passing[ready.reason] then return {status = "Progressing", message = ready.reason .. ": " .. ready.message} end
        return {status = "Degraded", message = ready.reason .. ": " .. ready.message}
```

## Flux

Flux's health checks read `Ready`, `Stalled` and `observedGeneration`, so they
work without configuration. A `Stalled` resource fails the Kustomization at
once. Any other failure keeps it waiting until its `timeout`. To fail at once on
a sync the app refused as well, add a check for each kind you use. This replaces
Flux's built-in check for the kind, so include `Stalled` as well.

```yaml
spec:
  wait: true
  healthCheckExprs:
    - apiVersion: arrchitect.dev/v1alpha1
      kind: Sonarr
      inProgress: status.observedGeneration != metadata.generation
      failed: >-
        status.conditions.exists(e, (e.type == 'Stalled' && e.status == 'True') ||
        (e.type == 'Ready' && e.status == 'False' && e.reason == 'SyncFailed'))
      current: status.conditions.exists(e, e.type == 'Ready' && e.status == 'True')
```

## kubectl

For a new resource, wait for a successful pass. Then inspect the generation,
reason and drift message.

```bash
kubectl -n media wait --for=condition=Ready sonarr/sonarr --timeout=2m
kubectl -n media get sonarr/sonarr -o yaml
```

For an edit, `Ready=True` can still describe the previous generation.
Check that `status.observedGeneration` matches `metadata.generation` and
that `Ready.reason` matches the requested mode. After changing a Secret
or parent policy the dependent resource's generation can stay the same.
Check its latest pass and reason as well.

In Observe mode a failed comparison leaves the last `Drifted` result in
place. Check `Ready` before relying on `Drifted=False`. For failures, use
the [reason table](operations.md#ready-is-false).

## Renaming an Indexer or Download Client

Renaming the Kubernetes resource creates a second one and deletes the first.
The item stays in the app only if the new resource exists before the old one is
deleted. Otherwise Arrchitect deletes the item, and the new resource creates it
again.

Flux and Helm create first, so one commit is enough. Argo CD deletes first, so
use two:

1. Add the resource under its new name and let Argo CD sync it. It reports
   `NameConflict`, which the health check above shows as Degraded.
2. Remove the old resource. The new one takes over the item.

`PruneLast=true` doesn't replace the first step. With the health check above,
the new resource is Degraded until the old one is gone, so the sync fails before
it deletes anything.

## Removing a Resource from Git

Check [deletion policies](guide.md#deletion) before allowing GitOps to
prune Kubernetes resources. Removing a download client manifest can
delete the item in the app even if the parent has `prune: false`.
[Uninstall the operator last](lifecycle.md#uninstalling).

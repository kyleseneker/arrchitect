# Quick Start

Start with a running Sonarr. You'll check whether it already knows about
`/data/media/tv`. Sonarr's configuration stays unchanged until you choose
to enforce the resource.

If you want to start with everything Sonarr already has, follow
[Adopt an existing app](export.md) instead. If you still need to deploy
the apps, see the [example stack](example-stack.md).

## 1. Install the Operator

You'll need Helm, kubectl and permission to install custom resource definitions
(CRDs). The examples use an existing `media` namespace for Sonarr and a separate
`arrchitect` namespace for the operator. Substitute your namespace, Service
address and paths throughout.

Skip the Helm command if Arrchitect already watches your namespace.

```bash
helm install arrchitect oci://ghcr.io/kyleseneker/charts/arrchitect \
  --namespace arrchitect --create-namespace --wait \
  --set watchNamespace=media
kubectl -n media get sonarr,sonarrindexer,sonarrdownloadclient
```

Use a Sonarr instance that Arrchitect doesn't already manage. If a resource
named `sonarr` exists, stop here. Applying this example over it could replace
its settings and change the policy for its indexers and download clients.

By default, the chart enables every supported app. See [Install with Helm](install.md)
to choose controllers, pin a version or limit access to Secrets.

## 2. Give Arrchitect the API Key

In Sonarr, open **Settings → General → Security**. If you already store
the API key in a Kubernetes Secret in `media`, use its name and key in
step 3. Otherwise, run this in Bash and paste the key at the prompt.

```bash
(
  set +x
  read -r -s -p 'Sonarr API key: ' key || exit 1
  printf '\n'
  [[ -n "$key" ]] || exit 1
  printf '%s' "$key" | kubectl -n media create secret generic sonarr-credentials \
    --from-file=api-key=/dev/stdin
)
```

The key stays out of the manifest and shell history. The operator needs an
address it can reach from its pod. A local port-forward works for the
[export CLI](export.md#usage) only.

## 3. Compare Without Writing

Save this as `sonarr.yaml` or download
[minimal-sonarr.yaml](https://github.com/kyleseneker/arrchitect/blob/main/examples/minimal-sonarr.yaml)
under that name. Use a directory that exists and is writable
**inside Sonarr's container**. Adding a root folder registers that path
in Sonarr. It doesn't provision storage.

```yaml
apiVersion: arrchitect.dev/v1alpha1
kind: Sonarr
metadata:
  name: sonarr
  namespace: media
spec:
  connection:
    url: http://sonarr.media.svc.cluster.local:8989
    apiKeySecretRef:
      name: sonarr-credentials
      key: api-key
  reconcile:
    driftPolicy: Observe
  rootFolders:
    - path: /data/media/tv
```

```bash
kubectl create --save-config -f sonarr.yaml
kubectl -n media wait --for=condition=Ready sonarr/sonarr --timeout=90s
kubectl -n media describe sonarr/sonarr
```

In **Conditions**, look for `Ready=True` with reason `Observed`. That means
the comparison ran. Read `Drifted` to see the result.

| Result | What it means |
| --- | --- |
| `Drifted=False` | Sonarr already lists this folder. |
| `Drifted=True` | The message names the missing root folder. Check the path before enabling writes. |
| `Ready=False` or the wait times out | Read the reason and message. [Troubleshoot the connection](operations.md#troubleshooting) before continuing. |

You can stop here. To end the trial, delete just the resource with
`kubectl delete -f sonarr.yaml`. This example leaves Sonarr and its Secret
in place.

## 4. Add the Folder If It's Missing

When you're ready, change `driftPolicy: Observe` to `driftPolicy: Enforce`
in the file. Apply it again and watch the **Reason** column.

```bash
kubectl apply -f sonarr.yaml
kubectl -n media get sonarr sonarr --watch
```

Wait for `Synced`, then press Ctrl+C. The old `Observed` result can still
show `Ready=True` while the operator processes your edit. In Sonarr, check
**Settings → Media Management → Root Folders**. The path should be present
once. Removing it from the manifest later stops managing it and leaves it in
Sonarr.

Next, [connect a download client](connections.md) or look up another
[app and its sample](apps.md).

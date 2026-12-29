# Install with Helm

Install one operator for the namespaces you want it to watch. You can run
the apps inside or outside the cluster. Arrchitect needs a reachable API
endpoint for each one. Deploy the apps, storage and networking separately.

Check the [supported Kubernetes versions](stability.md#kubernetes) and
[app versions](https://github.com/kyleseneker/arrchitect#supported-apps).
Use a Helm client with OCI support and an account that can install CRDs
and RBAC.

## Choose Namespaces and Controllers

Keep the operator in its own namespace, so deleting an app namespace doesn't
remove it. Before you delete an app namespace,
[remove the resources in it](lifecycle.md#remove-the-items-arrchitect-created).
Deleting the namespace also deletes the Secrets that cleanup needs. If
`watchNamespace` is set, it deletes the operator's permissions there too, and
the namespace can get stuck terminating.

Create the namespaces you want to watch first. For a new stack, create
`media` with `kubectl create namespace media`.

Save the following as `arrchitect-values.yaml`. This example watches only
`media` and enables Sonarr, Prowlarr and qBittorrent.

```yaml
watchNamespace: media
apps:
  sonarr: true
  prowlarr: true
  qbittorrent: true
  radarr: false
  lidarr: false
  readarr: false
  flaresolverr: false
  bazarr: false
  sabnzbd: false
  jellyfin: false
  plex: false
  seerr: false
  maintainerr: false
  tdarr: false
  autobrr: false
```

- By default, `watchNamespace` is empty and the operator watches every
  namespace. For several, use a comma-separated string such as
  `"media,media-test"`. Each namespace needs its own resources and Secrets.
- All apps default to enabled. Disabling an app skips its controller, CRDs
  and app-specific RBAC. Sonarr, Radarr, Lidarr and Readarr each include
  their indexer and download client kinds.
- Enable both ends of every [app reference](connections.md). Removing a
  controller from an existing installation can strand resources with
  [finalizers](lifecycle.md#uninstalling).

## Install and Verify

Choose a [release](https://github.com/kyleseneker/arrchitect/releases).
Use the version without the leading `v`. This example pins 0.12.1.

```bash
VERSION=0.12.1
helm install arrchitect oci://ghcr.io/kyleseneker/charts/arrchitect \
  --version "$VERSION" --namespace arrchitect --create-namespace \
  --values arrchitect-values.yaml --wait
kubectl -n arrchitect get deployment arrchitect
kubectl api-resources --api-group=arrchitect.dev
kubectl -n media get arrchitect
```

The Deployment should have a ready replica. For these values,
`kubectl api-resources` should list Sonarr, its indexer and download client
kinds, Prowlarr and QBittorrent. An empty resource list in `media` is
normal until you
[create your first resource](quickstart.md#2-give-arrchitect-the-api-key)
or [export an app](export.md).

Install the published chart, as above. The copy in the repository keeps a
placeholder version, 0.1.0, which each release replaces. Installed from a
checkout, it runs that old operator image unless you set `image.tag`.

The chart manages its CRDs by default. To manage them separately, apply
the CRD files from the matching release first and set `crds.enabled: false`.
Save your values for [upgrades](lifecycle.md). See the
[chart defaults](https://github.com/kyleseneker/arrchitect/blob/main/chart/arrchitect/values.yaml)
for resource limits, replica count and monitoring options.

## Permissions and Networking

The operator's ServiceAccount can get, list and watch Secrets in every
watched namespace. Specifying `watchNamespace` limits access to resources
and Secrets with a Role in each named namespace. CRDs remain cluster-wide.

Only give trusted users write access to Arrchitect resources. A user who can
create one can tell the operator to use a Secret in that namespace to
authenticate to an app. By default the chart adds read access to the
built-in `view` role and write access to `edit` and `admin` through aggregated
ClusterRoles. Set `rbac.aggregateClusterRoles: false` to manage grants yourself.
See the [security policy](https://github.com/kyleseneker/arrchitect/blob/main/SECURITY.md).

If you use NetworkPolicies, allow the operator to reach DNS, the Kubernetes
API and each app's API port. Allow the apps to reach each other too. For
example, Sonarr must be able to reach qBittorrent even when the operator
can reach both. The operator rejects loopback, link-local, unspecified and
cloud metadata addresses. For a private CA, [configure TLS](connections.md#tls).

## Verifying a Release

The release workflow signs the operator and CLI images, the chart and the
archive checksums with [cosign](https://docs.sigstore.dev/). Set `VERSION`
to your selected version without `v` and verify the artifacts before use.

```bash
identity="https://github.com/kyleseneker/arrchitect/.github/workflows/release.yml@refs/tags/v$VERSION"
issuer=https://token.actions.githubusercontent.com
for image in arrchitect arrchitect-cli charts/arrchitect; do
  cosign verify "ghcr.io/kyleseneker/$image:$VERSION" \
    --certificate-identity "$identity" --certificate-oidc-issuer "$issuer"
done
```

To inspect the operator image's software bill of materials, run

```bash
docker buildx imagetools inspect "ghcr.io/kyleseneker/arrchitect:$VERSION" \
  --format '{{ json .SBOM }}'
```

For a CLI archive, download the checksums file and its `.sigstore.json`
bundle into the same directory as the archive. Verify the signature and
check that your archive is listed as `OK`. The last command uses GNU coreutils.

```bash
cosign verify-blob arrchitect_${VERSION}_checksums.txt \
  --bundle arrchitect_${VERSION}_checksums.txt.sigstore.json \
  --certificate-identity "$identity" --certificate-oidc-issuer "$issuer"
sha256sum --ignore-missing -c arrchitect_${VERSION}_checksums.txt
```

# Adopt an Existing App

<a id="exporting-an-existing-app"></a>Use `arrchitect export` to turn a running app's settings into Kubernetes
resources. You can keep just one download client or manage most of an app.
The export starts in [Observe mode](guide.md#observe-mode), so you can
compare the result before allowing writes.

!!! warning "Keep plaintext credentials out of Git"
    By default, stdout includes a Secret with plaintext credentials. Use
    `--secret-file` to separate it from the manifest. Review both files
    outside your repository.

## Install

Download the `arrchitect-cli` archive for your platform from the
[release matching your operator](https://github.com/kyleseneker/arrchitect/releases).
[Verify the archive](install.md#verifying-a-release), extract the
`arrchitect` binary and put it on your `PATH`. The CLI also ships as
`ghcr.io/kyleseneker/arrchitect-cli` with the same version tag.

```bash
arrchitect version
arrchitect export -h
```

Export needs access to the app's API. The [operator](install.md) only
needs to be running when you apply the resources.

## Usage

This walkthrough reads Sonarr through a local port-forward. Prowlarr
already manages its indexers and Recyclarr manages its quality profiles,
custom formats, sizes and naming. Adjust the exclusions for
[your other tools](other-tools.md).

In one terminal, leave the port-forward running until the export finishes.

```bash
kubectl -n media port-forward svc/sonarr 8989:8989
```

In a second terminal, run the following in Bash. Paste Sonarr's key from
**Settings → General → Security**. Run the remaining steps in this same
terminal so `$work` still points to your private directory.

```bash
work=$(mktemp -d) && (
  set +x
  read -r -s -p 'Sonarr API key: ' key || exit 1
  printf '\n'
  [[ -n "$key" ]] || exit 1
  ARRCHITECT_API_KEY="$key" arrchitect export sonarr \
    --url http://localhost:8989 \
    --connection-url http://sonarr.media.svc.cluster.local:8989 \
    --namespace media \
    --exclude indexers,customFormats,qualityProfiles,qualityDefinitions,naming \
    --secret-file "$work/sonarr-secret.yaml" > "$work/sonarr.yaml"
) && printf 'Review files in %s\n' "$work"
```

`--url` is where the CLI reads Sonarr. `--connection-url` is where the
operator will reach it. If both can use the same address, omit the second
flag. Stop the port-forward with Ctrl+C. Resolve any export errors before
using the files.

## Output

| File | What to review |
| --- | --- |
| `sonarr.yaml` | One `Sonarr` document, followed by separate resources for the included download clients and indexers. |
| `sonarr-secret.yaml` | A Secret containing the API key and other readable credentials. Fill in masked values listed on stderr. |

Radarr, Lidarr and Readarr split out clients and indexers the same way.
The CLI omits defaults when an app reports them and warns about settings
it can't represent. Read the warnings before assuming you have a complete
copy. Export doesn't back up databases, media or history.

If a Sonarr, Radarr or Lidarr notification has a header that looks like
a credential, export skips the whole `headers` list and warns. The operator
leaves the live headers alone. A missing required Secret key instead
produces `SecretNotFound` on the resource that needs it.

A URL with a login or a key in it goes to the Secret where the field can
read one. An RSS feed's URL can't, so export leaves it in the config and
lists the field in a warning. Keep that config out of Git. Export can't
recognize a key inside a URL's path, such as a tracker's announce URL, so
check the URLs yourself.

### Keep Just One Download Client

1. In `sonarr.yaml`, keep the `Sonarr` document with its metadata,
   `spec.connection` and `spec.reconcile.driftPolicy: Observe`. Remove
   other settings you don't want managed. Keep any dependencies the
   client needs, such as tag labels, or ensure they exist in Sonarr.
2. Keep the `SonarrDownloadClient` document for the client you want.
   Remove the other documents from this **unapplied export**. Preserve
   `spec.name` exactly as it appears in Sonarr so the operator adopts it.
   Set `spec.deletionPolicy: Orphan` to keep the client if you later
   delete the resource.
3. If qBittorrent already has a Kubernetes resource, replace the explicit
   connection fields with [an `appRef`](connections.md#add-a-download-client).
   The CLI can't infer resource names from URLs. Keep client-specific
   settings such as `category`.
4. Remove unused Secret keys. If you already manage the Secret elsewhere,
   add any missing keys there and point the references at it. Check for
   credentials in both files before copying the reviewed manifest into Git.

Names like `Seed Box` and `Seed-Box` produce the same Kubernetes name, so
export adds a number to one of them and warns. You can change
`metadata.name` to something clearer, but keep `spec.name` intact.

## Applying the Result

Check for an existing resource that already manages this app. Merge changes
into its source manifest if one exists. Applying an export over it can
remove fields you manage today.

For a new installation, create the Secret first. Skip the first command
if another controller supplies it.

```bash
kubectl create -f "$work/sonarr-secret.yaml"
kubectl apply --dry-run=server --validate=strict -f "$work/sonarr.yaml"
kubectl apply -f "$work/sonarr.yaml"
kubectl get -f "$work/sonarr.yaml"
kubectl describe -f "$work/sonarr.yaml"
```

The dry run checks Kubernetes admission. The live Observe pass compares
the configuration inside Sonarr. Check **every resource** in the file.

- `Ready=False` means the comparison failed. [Resolve the reason](operations.md#troubleshooting)
  before trusting any prior drift result.
- `Ready=True` with reason `Observed` means the comparison ran. Inspect
  `Drifted=True` for unexpected differences. A missing item you intend
  to create is an expected difference.
- `Drifted=False` means the observable settings match. A masked password
  may still be [written once](guide.md#what-a-comparison-cant-tell-you).

When you're ready, change the parent Sonarr's `driftPolicy` to `Enforce`
in the manifest and apply it again through kubectl or GitOps. This enables
writes for its separate clients and indexers too. Wait for `Synced`, then
verify the client's category and connection in Sonarr. Remove the local
plaintext Secret file once you've stored its values securely.

## CLI Flags

```text
arrchitect export <app> --url <url> [flags]
```

| Flag | Description |
| --- | --- |
| `--url` | URL to read the app from |
| `--connection-url` | URL the operator should use, if different from `--url` |
| `--api-key` | API key, or `$ARRCHITECT_API_KEY` |
| `--username`, `--password` | Login for qBittorrent and Jellyfin, or `$ARRCHITECT_USERNAME` and `$ARRCHITECT_PASSWORD`. Jellyfin also takes `--api-key` instead, leaving the admin user's values to fill in |
| `--token` | Plex token, or `$ARRCHITECT_TOKEN` |
| `--name` | Name of the resource. Defaults to the app |
| `--namespace` | Namespace of the resource and Secret |
| `--secret` | Name of the Secret. Defaults to `<name>-credentials` |
| `--exclude` | Comma-separated top-level sections to omit, including PVR `indexers` or `downloadClients` |
| `--secret-file` | Write the Secret to this file instead of with the config |
| `--enforce` | Omit Observe and allow writes as soon as the result is applied |
| `--insecure-skip-verify` | Skip TLS verification for the export request only |

FlareSolverr and Maintainerr need no credentials. Every other app takes
`--api-key`, except as listed above.

For qBittorrent, forward the Web UI's port to the same local port. A
mismatched Host header can look like a bad password.

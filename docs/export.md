# Exporting an existing app

`arrchitect export` reads a running app and prints a config resource that
matches it, plus a Secret for its credentials. Sonarr, Radarr, Lidarr and
Readarr indexers and download clients come out as resources of their own, such
as `SonarrIndexer` and `SonarrDownloadClient`, each named after the config and
the item.

## Install

Download the `arrchitect-cli` archive for your platform from the
[releases page](https://github.com/kyleseneker/arrchitect/releases), or run
the `ghcr.io/kyleseneker/arrchitect-cli` image. Both are signed; see
[Verifying a release](guide.md#verifying-a-release).

## Usage

```bash
arrchitect export <app> --url <url> [flags] > config.yaml
```

From a workstation, through a port-forward:

```bash
kubectl -n media port-forward svc/sonarr 8989 &
arrchitect export sonarr \
  --url http://localhost:8989 \
  --connection-url http://sonarr.media.svc.cluster.local:8989 \
  --api-key "$SONARR_API_KEY" --namespace media > sonarr.yaml
```

From inside the cluster:

```bash
kubectl -n media run export --rm -i --quiet --restart=Never \
  --image ghcr.io/kyleseneker/arrchitect-cli:<version> \
  -- export sonarr --url http://sonarr.media.svc.cluster.local:8989 \
  --api-key "$SONARR_API_KEY" --namespace media > sonarr.yaml
```

| Flag | Description |
| --- | --- |
| `--url` | URL to read the app from |
| `--connection-url` | URL the operator should use, if different from `--url` |
| `--api-key` | API key, or `$ARRCHITECT_API_KEY` |
| `--username`, `--password` | Login for qBittorrent and Jellyfin, or `$ARRCHITECT_USERNAME` and `$ARRCHITECT_PASSWORD`. Jellyfin also takes `--api-key` instead, leaving the admin user's values to fill in |
| `--token` | Plex token, or `$ARRCHITECT_TOKEN` |
| `--name` | Name of the resource; defaults to the app |
| `--namespace` | Namespace of the resource and Secret |
| `--secret` | Name of the Secret; defaults to `<name>-credentials` |
| `--exclude` | Comma-separated spec fields to leave out |
| `--secret-file` | Write the Secret to this file instead of with the config |
| `--enforce` | Leave out observe mode |
| `--insecure-skip-verify` | Skip TLS certificate verification |

FlareSolverr and Maintainerr need no credentials. Every other app takes
`--api-key`, except as listed above.

## Output

Credentials the app returns are written to the Secret. Some apps return a few
in clear, such as Prowlarr's tracker logins, so export also treats a setting as
a credential when its name marks it as one, such as a username, password, key,
token, secret, cookie or webhook URL. Ones the app masks are left out of the
Secret and listed on stderr; add them before applying. Until then the resource
reports the missing key. Use `--secret-file` to keep the Secret out of a file
you commit.

A list can't be read from a Secret. When one of a notification's `headers` in
Sonarr, Radarr or Lidarr looks like a credential, export leaves `headers` out
and prints a warning, and the operator leaves them as set in the app.

Fields still at the app's defaults are omitted where the app reports its
defaults. The command also prints a warning for anything the resource can't
represent or the app doesn't report, such as a Plex preference Plex doesn't
list.

Use `--exclude` for parts managed by another tool, for example `indexers` when
Prowlarr syncs them, or `customFormats,qualityProfiles,qualityDefinitions` when
Recyclarr does; see [Sharing apps with other tools](other-tools.md).

## Applying the result

The resource is written in observe mode, `spec.reconcile.driftPolicy: Observe`,
so applying it changes nothing in the app. It should report `Ready` with
reason `Observed` and `Drifted` set to `False`. If `Drifted` is `True` instead,
its message lists what differs; resolve those before removing observe mode.

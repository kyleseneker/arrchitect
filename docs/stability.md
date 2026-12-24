# Stability and Support

The operator, Helm chart and CLI share a [semantic version](https://semver.org/).
Use them together.
Check the [release notes](https://github.com/kyleseneker/arrchitect/releases)
and [upgrade guide](lifecycle.md) before changing a pinned installation.

## Versions

| Release | What can change |
| --- | --- |
| Patch, such as `0.x.y` | Fixes and compatible changes. No breaking changes. |
| Minor, such as `0.x.0` | May include breaking changes before 1.0. The release notes list them first, with migration steps. |

This policy covers the API, chart values, CLI flags, metric names and status
condition reasons. Only the latest release gets fixes. See the
[security policy](https://github.com/kyleseneker/arrchitect/blob/main/SECURITY.md).

## API

The API is `arrchitect.dev/v1alpha1`. At alpha, any kind, field, default or
validation rule can change in a minor release.

It moves to `v1beta1` once the resource model has gone two minor releases
without a breaking change and runs in real installations.

- `v1beta1` starts from the `v1alpha1` schema as it stands, so the API server
  serves both without a conversion webhook.
- `v1alpha1` stays served for at least two minor releases after that, and the
  release notes say when it goes.
- From `v1beta1` on, the
  [Kubernetes deprecation policy](https://kubernetes.io/docs/reference/using-api/deprecation-policy/)
  for beta APIs applies. Deprecated fields and kinds stay for at least
  9 months or three minor releases, whichever is longer.

The [API reference](api.md) lists every kind and field.

## Apps

The [supported apps table](https://github.com/kyleseneker/arrchitect#supported-apps)
lists the oldest and newest supported versions. For a specific release,
use the README at that release's Git tag. Every stable release in a listed
range is supported.

A range normally starts at the version that was current 12 months before
the range was last set. Older versions leave the range only in a minor
Arrchitect release. New stable versions join once compatibility tests pass.
Renovate proposes each app update separately.

| App | Exception |
| --- | --- |
| Seerr | The range begins at 3.5.0, the first version whose setup the operator can run. |
| Maintainerr | 3.30.0 introduced Sonarr and Radarr tag exclusions. |
| Tdarr | 3.00.00 introduced the API keys the operator uses. |
| Readarr | Archived upstream. Its final development builds are supported. |

The first three ranges grow toward 12 months as releases age. Other
prereleases and development builds are outside support.

CI reconciles against real containers at both ends of each range. When a
range spans a major upgrade it also tests the previous major's newest
release. Intermediate releases aren't tested individually.

A newer setting can still require a specific app version. For example,
Jellyfin's `encoding.subtitleExtractionTimeoutMinutes` requires 12.0.
The resource's status identifies known unsupported settings and the
version they need.

## Kubernetes

Arrchitect supports the three newest Kubernetes minor versions with node
images available in the pinned kind release. Currently these are **1.35,
1.36 and 1.37**. CI installs the chart on each, upgrades from the last
release and reconciles against a real Sonarr.

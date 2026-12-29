# AGENTS.md

Guidance for coding agents working on Arrchitect. It starts with the design
every change has to fit, then covers how to change code safely here.
[CONTRIBUTING.md](CONTRIBUTING.md) has the full test table and the release
process, and this file links to it instead of repeating it.

Arrchitect is a Kubernetes operator, built with kubebuilder and
controller-runtime, that configures self-hosted media apps through their HTTP
APIs: Sonarr, Radarr, Lidarr, Readarr, Prowlarr, FlareSolverr, Bazarr,
qBittorrent, SABnzbd, Jellyfin, Plex, Seerr, Maintainerr, Tdarr and Autobrr. It
doesn't deploy the apps. Each app has a custom resource in
`arrchitect.dev/v1alpha1`, and its controller makes the app's settings match
the resource on every reconcile.

## Design rules

Every part of the code follows these. A change that needs to break one is a
design change, so raise it before writing the code.

1. **The resource owns what it declares, and only that.** Settings and items
   it leaves out stay as the app has them.
2. **Never delete what the operator didn't create.** Ownership is recorded in
   status, prune is opt-in, and adopted items are never deleted.
3. **Observe mode reports exactly what enforce mode would write.** There is
   one write path, gated by the drift policy, and no separate observe code.
4. **Model each app's own API.** Fields copy the app's names and limits. There
   is no passthrough, and errors spell app names as the apps do.
5. **Fail narrow, and say why.** One bad item holds back its kind, not the
   whole resource. Every failure reaches the status with a reason a person or
   a GitOps tool can act on.
6. **Reject at admission what admission can reject.** A CEL rule beats a
   sync-time error. The sync-time check stays only as a backstop.
7. **Use the platform before building our own.** That means Kubernetes
   conditions, events and finalizers, and controller-runtime's queue and
   backoff.
8. **One owner per policy.** Each decision, such as which failure maps to
   which reason and retry, lives in one place you can read top to bottom.
9. **Secrets stay in Secrets.** Never in a spec, status, event or log line.

## Layers

Each package does one job, and imports only point down. Nothing in the engine
or the foundation knows about controllers. A controller keeps only what's
specific to its app. Anything two controllers need goes in a lower layer, and
anything that isn't about Kubernetes resources goes lower still.

| Layer | Packages |
| --- | --- |
| Entry | `cmd/operator` and `internal/operator`: the manager, flags and which controllers run. `cmd/cli` and `internal/export`: `arrchitect export`, which writes a resource from a running app. |
| Controllers | `internal/controller/<group>/`: one controller per app, with its sync logic and the payloads only that app uses. The PVR apps share theirs in `controller/pvr`, and Prowlarr's is in `controller/indexers`. |
| Controller support | `controller/reconciler`: the pass, lifecycle and finalizers, the failure table, status, watches and connections. `controller/appref`: following an appRef, and its watches. `controller/secretref`: the Secrets a spec's fields name, and the Secret watch. |
| Clients | `internal/client/<app>/`: an HTTP client for one app, and nothing else. |
| Engine | `internal/engine`: app definitions, passes and their writes, ownership, stages and name lookups. `internal/provider`: the provider payloads and schema listing the PVR apps and Prowlarr share. |
| Foundation | `internal/httpapi`: the HTTP client, its SSRF guard and `APIError`. `internal/secrets`: reading Secrets, redaction and masked-secret digests. `internal/jsondiff`: merging a declared item over the app's. `internal/failure`: an error type with a kind, and `Join`. |

`api/` holds the CRD types, which every layer reads. `api/common/v1alpha1/`
holds the types several apps share.

Outside the Go code:

- `chart/arrchitect/`: the Helm chart and its `values.schema.json`.
- `config/samples/`: one readable sample per kind. `examples/`: complete setups
  users copy.
- `test/compat/`: each app in a container, reconciled from the fixtures in
  `test/compat/testdata/`. `test/envtest/`: the CRDs, samples and admission
  rules against a real API server. `test/consistency/`: checks that the chart,
  CRDs, README, Renovate config and API docs agree with the code.

## One reconcile pass

Every kind runs the same pass, in `controller/reconciler`. A controller
supplies only how to connect, what to check and what to sync, as a
`reconciler.Integration`. Its `Reconcile` and `SetupWithManager` hand off to
that integration, which does the rest: reading the resource, the finalizer and
deletion, the status and events, when to try again, and every watch.

- `New` and `NewList` name the kind. A kind with appRefs sets `AppRefs` and
  `RefKinds`, and the integration watches those kinds and the Secrets they use.
- `Connect` builds the app's client with `reconciler.Dial`, and signs in where
  the app needs it. Cleanup reuses it.
- `Check` runs before a sync, never before cleanup. It holds the health probe
  and any spec check that mustn't block deleting what the operator created.
- `Sync` brings the app in line through the `engine.Pass` it's given, and
  returns what failed.
- `Cleanup` deletes what the resource owns, for `deletionPolicy: Delete`.

Copy `TdarrReconciler` in `internal/controller/transcode/tdarr_controller.go`
for a new controller. Maintainerr shows appRefs, and qBittorrent shows a
sign-in in `Connect`. An item that belongs to an app resource, such as a
SonarrIndexer, copies the `ObjectReconciler` in
`internal/controller/pvr/pvrobject_controller.go`: its `Governor` reads the app
resource's drift policy and interval. An app that needs its own header, timeout
or redirect handling exports them as `HTTPOptions()` from its client package,
which `arrchitect export` uses too.

## Failures

A failure carries its kind from where it happens, and one table turns the kind
into the status reason and the next pass. The table is in
`internal/controller/reconciler/outcome.go`, and
[docs/operations.md](docs/operations.md#retries) says the same for users.
Nothing else decides a reason or a retry.

- Mark a failure where it happens, such as `failure.InvalidConfig.Errorf` for
  a spec problem, or `failure.Unauthorized` for refused credentials the app
  doesn't answer with 401 or 403. `httpapi`, `secrets` and `appref` mark their
  own.
- A failure that backs off is returned as an error, and controller-runtime's
  rate limiter retries it. Don't add your own retry or `Requeue`.
- `Sync` returns each failure as an `error`, wrapped with `%w` and prefixed
  with the kind and item, such as `notifications(Discord): %w`. A pass whose
  failures are all of one kind takes that kind's reason, and any mix reads
  `SyncFailed`. Join errors with `failure.Join`, not `errors.Join`, which
  keeps a status message on one line.

## Writes, ownership and prune

- Send every write to an app through `engine.Writes` (`Apply`, `Sync`,
  `Prune`), so observe mode reports exactly what enforce mode would write.
- `status.managedResources` records what the operator created. Prune and
  `deletionPolicy: Delete` only ever delete those. Never delete an item the
  operator didn't create.
- An item the app already had is adopted: updated to match, never owned,
  never deleted.
- An indexer or download client resource owns each item under its ID in
  `status.managedIds`. Every pass and delete compares the ID, and gives the item
  up if the app has another one under that name. `status.id` only shows the
  current item's ID, which may be an adopted one's.
- It also gives the item up instead of deleting it when another resource
  configures it now. That resource takes over the ownership, by app address, name
  and ID, in its next pass or its own deletion. A restart in between, or an item
  with no recorded ID, leaves the item adopted.
- `status.appUrl` records the address of the app the ownership belongs to. A
  pass that reaches another address starts with nothing owned, and a deletion
  there removes nothing.
- Kinds that name each other are written in stages through `engine.Stages`. A
  kind whose items name another kind goes in a later stage, so the IDs exist
  when it's built. A kind that can't be built is left out whole, neither
  written nor pruned.
- Apps read secrets back masked, so a change is noticed by comparing a digest
  of what this resource last wrote, through `secrets.SecretsDiffer`.
- A pass reads its resource through the reconciler's `APIReader`, past the
  cache, so it never starts from ownership older than the last status write.
  Set it when you wire a new controller in `cmd/operator/main.go`.

## Agree on these first

Open an issue, or ask in the pull request, before you:

- Change the design above.
- Make a breaking API change: rename or remove a json field, change a field's
  type, or tighten validation. These break existing resources, so they're
  planned into a minor release and documented in its notes.
- Change an app's supported version range. Ranges follow
  [docs/stability.md](docs/stability.md#apps), and floors only move in a minor
  release.
- Add an app. Start with the "Support a new app" issue form, which asks for the
  app's API docs and the settings people want managed.

Maintainers cut releases, so leave tags and release notes alone. Renovate opens
routine dependency and tool updates, so a pull request only adds or bumps a
dependency when the change needs it.

## Commands

```bash
make help                                          # every target
go test ./internal/controller/pvr/ -run TestName   # one package or test while you work
make lint                                          # golangci-lint, including kube-api-linter
make test                                          # unit, envtest and consistency tests
make test-chart                                    # the chart's helm-unittest suites
make manifests generate sync-crds api-docs         # regenerate after any change under api/
make verify-crds verify-api-docs                   # generated files match, once committed
make test-compat COMPAT_RUN=TestSonarr             # one app in a container, against the real app
make test-e2e                                      # the image and chart in a kind cluster
```

`test/envtest` needs `KUBEBUILDER_ASSETS`, which `make test` sets. To run it on
its own, copy the variable from the `test` target in the Makefile.

`make test-compat` needs Docker, or Podman with `CONTAINER_TOOL=podman`, and
`make test-e2e` needs Docker. Both take several minutes. CI runs them on every
pull request, but running compat for the apps you changed catches API mismatches
sooner. `COMPAT_VERSIONS=oldest` tests each app's oldest supported release.
Where containers aren't available, `go vet -tags compat ./test/compat/` at least
checks that the compat suite compiles.

## Before you call it done

Run what matches the change, then the full gate:
`make lint test test-chart verify-crds verify-api-docs`. CI runs the same
targets, plus compat and e2e.

| You changed | Also run or check |
| --- | --- |
| `api/` | `make manifests generate sync-crds api-docs` and commit the output. The verify targets compare against git, so they fail until it's committed. |
| A controller, client or `internal/export/` | The package's tests with `go test`. A new or changed field also needs a compat fixture value (see below), and `make test-compat COMPAT_RUN=Test<App>` if you can run containers. |
| `chart/` | `make test-chart` and `helm lint chart/arrchitect`. A new value goes in `values.yaml` and `values.schema.json`. |
| `config/samples/` or `examples/` | `make test`. envtest creates every resource in them on a real API server, which rejects unknown fields. |
| YAML in docs | Nothing tests it. Check each field against `docs/api.md`. |
| `docs/` or `mkdocs.yml` | `make docs`, which fails on a broken link. A new page also goes in the `nav` in `mkdocs.yml`. Link to files outside `docs/` by their GitHub URL. |
| `test/compat/` | `make test-compat COMPAT_RUN=Test<App>` for the case you changed, or at least `go vet -tags compat ./test/compat/` |
| `README.md` | `go test ./test/consistency/...`, which checks the supported-apps table. Keep links relative. |

## Generated files

Never edit these by hand. Change the source, then regenerate.

| File | Source | Command |
| --- | --- | --- |
| `api/**/zz_generated.deepcopy.go` | the API types | `make generate` |
| `config/crd/bases/*.yaml` | the API types and markers | `make manifests` |
| `config/rbac/role.yaml` | the controllers' `kubebuilder:rbac` markers | `make manifests` |
| `chart/arrchitect/files/crds/*.yaml` | `config/crd/bases/` | `make sync-crds` |
| `docs/api.md` | the API doc comments | `make api-docs` |

## Changing the API

- A field copies the app's own API key in camelCase. When the app's key is
  snake_case or lowercase, write initialisms as words: `useAutoTmm`,
  `transcodeCpu`. `test/consistency` rejects capitals in a row unless the name
  copies the app's key and is listed in `mirroredCapitals`.
- When the key is cryptic, use the label from the app's settings page instead.
  Plex's `FSEventLibraryUpdatesEnabled` is `scanMyLibraryAutomatically`. Don't
  make up a third name.
- A setting the app takes as one string is a string here, even when it holds
  several values. A few, such as Autobrr's `tags`, are lists that the operator
  joins.
- A connection field for a host name is always `host`, even where the app calls
  it `hostname`.
- Use `enable` or `enabled`, whichever the app uses.
- A reference to another item in the same app ends in `Name`, such as
  `downloadClientName`. `Ref` is only for Kubernetes object references, such as
  `appRef` and `apiKeySecretRef`.
- Go field names use Go's initialisms (`BaseURL`, `UseSSL`, `ProfileID`). The
  json tag holds the name users write.
- A settings list is tagged `omitzero`, not `omitempty`, when an empty one means
  something to the app. `[]` then clears it, and leaving it out keeps the app's.
- An optional string is a pointer with no minimum length when an empty one means
  something to the app, and its comment says what. Otherwise it keeps
  `MinLength=1`.
- Every field's doc comment starts with its json name, and equivalent fields
  read the same across apps. These comments become `docs/api.md` and the CRD
  descriptions.
- Keep sibling apps consistent. A capability added to Sonarr goes to Radarr,
  Lidarr and Readarr too, unless the app lacks it. Then `docs/guide.md` says
  which app lacks what.
- A new field needs the type with its kubebuilder markers, the controller
  mapping, export support, and a value in the compat fixture
  (`test/compat/testdata/<app>.yaml`) so CI tests it against the real app. Add
  it to the kind's sample when the sample shows similar fields. If only newer
  releases of the app have it, list it in the case's `newerFields`. A compat
  case (`compatCase` in `test/compat/main_test.go`) has a fixture, an `update`
  patch that changes what the first reconcile created, a `prune` patch that
  removes or renames some of it, `newerFields`, and an `export` check.
- A value the app refuses and admission can see goes in a CEL rule, tested in
  `TestAdmissionRules` in `test/envtest/apply_test.go`. Rules run against a
  cost budget, and one that walks a list of objects can exceed it.
- A breaking change gets `!` in the commit and an Upgrading line in the release
  notes. The API is `v1alpha1`, so a minor release may break it, but prefer
  additive changes.

## Code and tests

- Tests use testify's `require` and `assert`, never `t.Fatal` or `t.Error`.
  Inside an `httptest` handler goroutine, use `assert`, since `require` can't
  stop the test from there.
- A test lives in the `_test.go` file that mirrors the source file it tests.
  Shared test helpers go in a package such as `internal/testnet`, not in
  topic-named test files.
- Write comments only for what the code can't say. Don't add comments that
  restate the next line.
- Errors spell app names as the apps do, through `httpapi.AppName`:
  `Maintainerr has no Radarr server named "M"`,
  `Tdarr has more than one node named "T"`. The lint config allows a capital
  first letter in an error string only for an app name.

## Safety

- Never put a credential in a spec, status, event or log line. Read Secrets
  through `secrets.ResolveSecretKeyRef`, which registers each value for
  redaction, and pass any text an app sends back, such as an error body,
  through `secrets.Redact` before it goes into an error.
- TLS verification stays on unless the user sets `insecureSkipVerify`. Build
  every client a controller uses through `reconciler.Dial`, which applies the
  connection's TLS settings and the app's name, including for the target of an
  `appRef`.
- The HTTP client refuses loopback, link-local, unspecified and cloud
  metadata addresses, follows redirects only on the app's own host and caps
  response bodies. Don't weaken that. Tests serve fake apps with
  `testnet.Serve` or pass `httpapi.WithTransport`.

## Things that have caught us before

- Sonarr, Radarr, Lidarr, Readarr and Prowlarr leave null fields out of their
  responses. Check whether a key is present instead of reading it as null.
- App API keys often appear in code and tests as strings, such as Jellyfin's
  `"PublishedServerUriBySubnet"`. Renaming a Go identifier must not touch them.
  Several controllers map fields to app keys through the json tag (Jellyfin
  pascal-cases it, Tdarr sends it as is), so changing a json tag changes what
  the app receives.
- The PVR sync takes a provider's config contract from the app's schema.
  Prowlarr's guess `<implementation>Settings`.
- Changing a field from an object to a list breaks server-side apply of
  resources already stored. Avoid it, or put the one-off fix in the release
  notes.
- A scoped API key, as Autobrr allows, gets 403 on kinds the operator doesn't
  own. Prune and clean up through an `engine.Kind` list (`Pass.PruneKinds`,
  `Ownership.CleanupKinds`), which never lists a kind the operator owns nothing
  of. Compat can't catch this, because its key has every scope.
- qBittorrent 5.3 answers a bad password and a Host header that doesn't match
  its port with the same bare 401.
- Seerr's CSRF protection blocks API writes, so the operator leaves that
  setting alone on purpose.

## Docs and YAML

- Write short, plain sentences. Avoid colon-then-reveal sentences,
  "not X, but Y", em dashes, stacked clauses and cute phrasing. Taglines have
  no trailing period.
- Spell apps as they do: qBittorrent, SABnzbd, Seerr, FlareSolverr. Never write
  "Servarr". Name the apps, or say "PVR apps". Readarr is archived upstream,
  not deprecated, and supported at its final releases.
- Lead with plain manifests or the apps' official charts, not a generic chart
  such as app-template.
- In YAML, use `http://<app>.media.svc.cluster.local:<port>`, namespace
  `media`, Secrets named `<thing>-credentials` with kebab-case keys such as
  `api-key`, media under `/data/media/<tv|movies|music|books>`, download
  categories `tv`, `movies`, `music` and `books`, and placeholders on
  `example.com`. Don't name trackers or piracy sites; for a real indexer, use
  Internet Archive.
- Keep links in `README.md` relative. The release copies it into the chart and
  points them at the tag.

## Pull requests

- Pull requests are squash merged, and the title becomes the commit subject.
  Write the title as a Conventional Commit with the app or area as the scope:
  `fix(tdarr): ...`, `feat(chart)!: ...`. A `!` marks a change that needs
  action on upgrade.
- `feat` and `fix` titles should read as a change a user would notice. They
  feed the release notes and the Artifact Hub changelog. `docs`, `test`, `ci`,
  `refactor` and most `chore` changes are left out of both.
- Fill in the pull request template, including which app versions you tested
  against. These integrations mostly break against real APIs, so say what you
  actually ran.
- Keep a pull request to one change.

## Keeping this file current

When a command, path or rule changes, change it here in the same commit. A
stale instruction is worse than none.

Weigh a new rule against the design before adding it. A rule that follows
from the design, or records an app's quirk, belongs here. A rule that only
patches one review finding is usually a sign the design needs a line instead,
so change the design and let the rule follow from it.

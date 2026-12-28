package envtest

import (
	"context"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	coordinationv1 "k8s.io/api/coordination/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	apimeta "k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"

	automationv1alpha1 "github.com/kyleseneker/arrchitect/api/automation/v1alpha1"
	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	curationv1alpha1 "github.com/kyleseneker/arrchitect/api/curation/v1alpha1"
	downloadsv1alpha1 "github.com/kyleseneker/arrchitect/api/downloads/v1alpha1"
	indexersv1alpha1 "github.com/kyleseneker/arrchitect/api/indexers/v1alpha1"
	mediaserversv1alpha1 "github.com/kyleseneker/arrchitect/api/mediaservers/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	requestsv1alpha1 "github.com/kyleseneker/arrchitect/api/requests/v1alpha1"
	subtitlesv1alpha1 "github.com/kyleseneker/arrchitect/api/subtitles/v1alpha1"
	transcodev1alpha1 "github.com/kyleseneker/arrchitect/api/transcode/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/automation"
	"github.com/kyleseneker/arrchitect/internal/controller/curation"
	"github.com/kyleseneker/arrchitect/internal/controller/downloads"
	"github.com/kyleseneker/arrchitect/internal/controller/indexers"
	"github.com/kyleseneker/arrchitect/internal/controller/mediaservers"
	"github.com/kyleseneker/arrchitect/internal/controller/pvr"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/controller/requests"
	"github.com/kyleseneker/arrchitect/internal/controller/subtitles"
	"github.com/kyleseneker/arrchitect/internal/controller/transcode"
	"github.com/kyleseneker/arrchitect/internal/operator"
)

// controllerCase describes one kind well enough to drive it through a create,
// reconcile and delete against a real API server.
type controllerCase struct {
	name        string
	addToScheme func(*runtime.Scheme) error
	newCR       func(url string) client.Object
	newObj      func() client.Object
	newRec      func(client.Client, *runtime.Scheme) reconcile.Reconciler
}

func appConn(url string) commonv1alpha1.AppConnection {
	return commonv1alpha1.AppConnection{
		URL:             url,
		APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "app-credentials", Key: "api-key"},
	}
}

func secretRef(key string) commonv1alpha1.SecretKeyRef {
	return commonv1alpha1.SecretKeyRef{Name: "app-credentials", Key: key}
}

func orphan() *commonv1alpha1.ReconcileConfig {
	p := "Orphan"
	return &commonv1alpha1.ReconcileConfig{DeletionPolicy: p}
}

func meta(name string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Name: name, Namespace: "default"}
}

func controllerCases() []controllerCase {
	return []controllerCase{
		{
			name:        "Bazarr",
			addToScheme: subtitlesv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &subtitlesv1alpha1.Bazarr{} },
			newCR: func(url string) client.Object {
				return &subtitlesv1alpha1.Bazarr{
					ObjectMeta: meta("bazarr"),
					Spec:       subtitlesv1alpha1.BazarrSpec{Connection: appConn(url), Reconcile: orphan()},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &subtitles.BazarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Maintainerr",
			addToScheme: curationv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &curationv1alpha1.Maintainerr{} },
			newCR: func(url string) client.Object {
				return &curationv1alpha1.Maintainerr{
					ObjectMeta: meta("maintainerr"),
					Spec: curationv1alpha1.MaintainerrSpec{
						Connection: curationv1alpha1.MaintainerrConnection{URL: url}, Reconcile: orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &curation.MaintainerrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Autobrr",
			addToScheme: automationv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &automationv1alpha1.Autobrr{} },
			newCR: func(url string) client.Object {
				return &automationv1alpha1.Autobrr{
					ObjectMeta: meta("autobrr"),
					Spec:       automationv1alpha1.AutobrrSpec{Connection: appConn(url), Reconcile: orphan()},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &automation.AutobrrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Sabnzbd",
			addToScheme: downloadsv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &downloadsv1alpha1.Sabnzbd{} },
			newCR: func(url string) client.Object {
				return &downloadsv1alpha1.Sabnzbd{
					ObjectMeta: meta("sabnzbd"),
					Spec:       downloadsv1alpha1.SabnzbdSpec{Connection: appConn(url), Reconcile: orphan()},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &downloads.SabnzbdReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Sonarr",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.Sonarr{} },
			newCR: func(url string) client.Object {
				return &pvrv1alpha1.Sonarr{
					ObjectMeta: meta("sonarr"),
					Spec:       pvrv1alpha1.SonarrSpec{Connection: appConn(url), Reconcile: orphan()},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &pvr.SonarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "SonarrIndexer",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.SonarrIndexer{} },
			newCR: func(string) client.Object {
				return &pvrv1alpha1.SonarrIndexer{
					ObjectMeta: meta("sonarr-indexer"),
					Spec: pvrv1alpha1.SonarrIndexerSpec{
						SonarrRef: commonv1alpha1.LocalObjectReference{Name: "sonarr"}, DeletionPolicy: "Orphan",
						Indexer: commonv1alpha1.Indexer{Name: "x", Protocol: "torrent", Implementation: "Torznab"},
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return pvr.NewObjectReconciler(pvr.SonarrIndexers, c, nil, events.NewFakeRecorder(50), nil)
			},
		},
		{
			name:        "SonarrDownloadClient",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.SonarrDownloadClient{} },
			newCR: func(string) client.Object {
				return &pvrv1alpha1.SonarrDownloadClient{
					ObjectMeta: meta("sonarr-download-client"),
					Spec: pvrv1alpha1.SonarrDownloadClientSpec{
						SonarrRef: commonv1alpha1.LocalObjectReference{Name: "sonarr"}, DeletionPolicy: "Orphan",
						DownloadClient: commonv1alpha1.DownloadClient{
							Name: "x", Protocol: "torrent", Implementation: "QBittorrent", Host: "qbittorrent", Port: 8080,
						},
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return pvr.NewObjectReconciler(pvr.SonarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil)
			},
		},
		{
			name:        "Prowlarr",
			addToScheme: indexersv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &indexersv1alpha1.Prowlarr{} },
			newCR: func(url string) client.Object {
				return &indexersv1alpha1.Prowlarr{
					ObjectMeta: meta("prowlarr"),
					Spec:       indexersv1alpha1.ProwlarrSpec{Connection: appConn(url), Reconcile: orphan()},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &indexers.ProwlarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Jellyfin",
			addToScheme: mediaserversv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &mediaserversv1alpha1.Jellyfin{} },
			newCR: func(url string) client.Object {
				return &mediaserversv1alpha1.Jellyfin{
					ObjectMeta: meta("jellyfin"),
					Spec: mediaserversv1alpha1.JellyfinSpec{
						Connection: mediaserversv1alpha1.JellyfinConnection{URL: url},
						AdminUser: mediaserversv1alpha1.JellyfinAdminUser{
							UsernameSecretRef: secretRef("username"), PasswordSecretRef: secretRef("password"),
						},
						Reconcile: orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &mediaservers.JellyfinReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Seerr",
			addToScheme: requestsv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &requestsv1alpha1.Seerr{} },
			newCR: func(url string) client.Object {
				ref := secretRef("api-key")
				return &requestsv1alpha1.Seerr{
					ObjectMeta: meta("seerr"),
					Spec: requestsv1alpha1.SeerrSpec{
						Connection: requestsv1alpha1.SeerrConnection{URL: url, APIKeySecretRef: &ref},
						Reconcile:  orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &requests.SeerrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "QBittorrent",
			addToScheme: downloadsv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &downloadsv1alpha1.QBittorrent{} },
			newCR: func(url string) client.Object {
				return &downloadsv1alpha1.QBittorrent{
					ObjectMeta: meta("qbittorrent"),
					Spec: downloadsv1alpha1.QBittorrentSpec{
						Connection: downloadsv1alpha1.QBittorrentConnection{
							URL:               url,
							UsernameSecretRef: secretRef("username"),
							PasswordSecretRef: secretRef("password"),
						},
						Reconcile: orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &downloads.QBittorrentReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Radarr",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.Radarr{} },
			newCR: func(url string) client.Object {
				return &pvrv1alpha1.Radarr{
					ObjectMeta: meta("radarr"),
					Spec: pvrv1alpha1.RadarrSpec{
						Connection: appConn(url),
						Reconcile:  orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &pvr.RadarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "RadarrIndexer",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.RadarrIndexer{} },
			newCR: func(string) client.Object {
				return &pvrv1alpha1.RadarrIndexer{
					ObjectMeta: meta("radarr-indexer"),
					Spec: pvrv1alpha1.RadarrIndexerSpec{
						RadarrRef: commonv1alpha1.LocalObjectReference{Name: "radarr"}, DeletionPolicy: "Orphan",
						Indexer: commonv1alpha1.Indexer{Name: "x", Protocol: "torrent", Implementation: "Torznab"},
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return pvr.NewObjectReconciler(pvr.RadarrIndexers, c, nil, events.NewFakeRecorder(50), nil)
			},
		},
		{
			name:        "RadarrDownloadClient",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.RadarrDownloadClient{} },
			newCR: func(string) client.Object {
				return &pvrv1alpha1.RadarrDownloadClient{
					ObjectMeta: meta("radarr-download-client"),
					Spec: pvrv1alpha1.RadarrDownloadClientSpec{
						RadarrRef: commonv1alpha1.LocalObjectReference{Name: "radarr"}, DeletionPolicy: "Orphan",
						DownloadClient: commonv1alpha1.DownloadClient{
							Name: "x", Protocol: "torrent", Implementation: "QBittorrent", Host: "qbittorrent", Port: 8080,
						},
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return pvr.NewObjectReconciler(pvr.RadarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil)
			},
		},
		{
			name:        "Lidarr",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.Lidarr{} },
			newCR: func(url string) client.Object {
				return &pvrv1alpha1.Lidarr{
					ObjectMeta: meta("lidarr"),
					Spec: pvrv1alpha1.LidarrSpec{
						Connection: appConn(url),
						Reconcile:  orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &pvr.LidarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "LidarrIndexer",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.LidarrIndexer{} },
			newCR: func(string) client.Object {
				return &pvrv1alpha1.LidarrIndexer{
					ObjectMeta: meta("lidarr-indexer"),
					Spec: pvrv1alpha1.LidarrIndexerSpec{
						LidarrRef: commonv1alpha1.LocalObjectReference{Name: "lidarr"}, DeletionPolicy: "Orphan",
						Indexer: commonv1alpha1.Indexer{Name: "x", Protocol: "torrent", Implementation: "Torznab"},
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return pvr.NewObjectReconciler(pvr.LidarrIndexers, c, nil, events.NewFakeRecorder(50), nil)
			},
		},
		{
			name:        "LidarrDownloadClient",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.LidarrDownloadClient{} },
			newCR: func(string) client.Object {
				return &pvrv1alpha1.LidarrDownloadClient{
					ObjectMeta: meta("lidarr-download-client"),
					Spec: pvrv1alpha1.LidarrDownloadClientSpec{
						LidarrRef: commonv1alpha1.LocalObjectReference{Name: "lidarr"}, DeletionPolicy: "Orphan",
						DownloadClient: commonv1alpha1.DownloadClient{
							Name: "x", Protocol: "torrent", Implementation: "QBittorrent", Host: "qbittorrent", Port: 8080,
						},
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return pvr.NewObjectReconciler(pvr.LidarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil)
			},
		},
		{
			name:        "Readarr",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.Readarr{} },
			newCR: func(url string) client.Object {
				return &pvrv1alpha1.Readarr{
					ObjectMeta: meta("readarr"),
					Spec: pvrv1alpha1.ReadarrSpec{
						Connection: appConn(url),
						Reconcile:  orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &pvr.ReadarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "ReadarrIndexer",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.ReadarrIndexer{} },
			newCR: func(string) client.Object {
				return &pvrv1alpha1.ReadarrIndexer{
					ObjectMeta: meta("readarr-indexer"),
					Spec: pvrv1alpha1.ReadarrIndexerSpec{
						ReadarrRef: commonv1alpha1.LocalObjectReference{Name: "readarr"}, DeletionPolicy: "Orphan",
						Indexer: commonv1alpha1.Indexer{Name: "x", Protocol: "torrent", Implementation: "Torznab"},
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return pvr.NewObjectReconciler(pvr.ReadarrIndexers, c, nil, events.NewFakeRecorder(50), nil)
			},
		},
		{
			name:        "ReadarrDownloadClient",
			addToScheme: pvrv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &pvrv1alpha1.ReadarrDownloadClient{} },
			newCR: func(string) client.Object {
				return &pvrv1alpha1.ReadarrDownloadClient{
					ObjectMeta: meta("readarr-download-client"),
					Spec: pvrv1alpha1.ReadarrDownloadClientSpec{
						ReadarrRef: commonv1alpha1.LocalObjectReference{Name: "readarr"}, DeletionPolicy: "Orphan",
						DownloadClient: commonv1alpha1.DownloadClient{
							Name: "x", Protocol: "torrent", Implementation: "QBittorrent", Host: "qbittorrent", Port: 8080,
						},
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return pvr.NewObjectReconciler(pvr.ReadarrDownloadClients, c, nil, events.NewFakeRecorder(50), nil)
			},
		},
		{
			name:        "FlareSolverr",
			addToScheme: indexersv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &indexersv1alpha1.FlareSolverr{} },
			newCR: func(url string) client.Object {
				return &indexersv1alpha1.FlareSolverr{
					ObjectMeta: meta("flaresolverr"),
					Spec: indexersv1alpha1.FlareSolverrSpec{
						Connection: indexersv1alpha1.FlareSolverrConnection{URL: url},
						Reconcile:  orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &indexers.FlareSolverrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Plex",
			addToScheme: mediaserversv1alpha1.AddToScheme,
			newObj:      func() client.Object { return &mediaserversv1alpha1.Plex{} },
			newCR: func(url string) client.Object {
				return &mediaserversv1alpha1.Plex{
					ObjectMeta: meta("plex"),
					Spec: mediaserversv1alpha1.PlexSpec{
						Connection: mediaserversv1alpha1.PlexConnection{URL: url, TokenSecretRef: secretRef("token")},
						Reconcile:  orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &mediaservers.PlexReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
		{
			name:        "Tdarr",
			addToScheme: transcodev1alpha1.AddToScheme,
			newObj:      func() client.Object { return &transcodev1alpha1.Tdarr{} },
			newCR: func(url string) client.Object {
				return &transcodev1alpha1.Tdarr{
					ObjectMeta: meta("tdarr"),
					Spec: transcodev1alpha1.TdarrSpec{
						Connection: appConn(url),
						Reconcile:  orphan(),
					},
				}
			},
			newRec: func(c client.Client, s *runtime.Scheme) reconcile.Reconciler {
				return &transcode.TdarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
			},
		},
	}
}

// Every kind must persist status through the subresource and, without a delete
// policy, hold no finalizer. Both are API-server behaviours a fake client fakes away.
func TestControllersPersistStatusAndReleaseOnDelete(t *testing.T) {
	cases := controllerCases()
	crds, err := filepath.Glob(filepath.Join("..", "..", "config", "crd", "bases", "*.yaml"))
	require.NoError(t, err)
	require.Len(t, cases, len(crds), "every kind needs a case here")
	adders := make([]func(*runtime.Scheme) error, 0, len(cases))
	for _, tc := range cases {
		adders = append(adders, tc.addToScheme)
	}
	c := startAPIServerWith(t, adders...)
	url := fakeAppServer(t)
	ctx := context.Background()

	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("app-credentials"),
		Data: map[string][]byte{
			"api-key":  []byte("k"),
			"username": []byte("u"),
			"password": []byte("p"),
			"token":    []byte("t"),
		},
	}), "creating secret")

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cr := tc.newCR(url)
			require.NoError(t, c.Create(ctx, cr), "creating CR")
			key := client.ObjectKeyFromObject(cr)
			r := tc.newRec(c, c.Scheme())

			_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
			require.NoError(t, err, "reconcile")

			got := tc.newObj()
			require.NoError(t, c.Get(ctx, key, got), "re-reading CR")
			conditions := got.(interface {
				GetConfigStatus() *commonv1alpha1.ConfigStatus
			}).GetConfigStatus().Conditions
			assert.NotNil(t, apimeta.FindStatusCondition(conditions, reconciler.ConditionReady),
				"no Ready condition persisted; the status subresource write did not land")
			require.Empty(t, got.GetFinalizers(), "an orphan resource must not wait on the operator to be deleted")
			assert.Equal(t, cr.GetGeneration(), got.GetGeneration(), "reconciling changed the spec")

			require.NoError(t, c.Delete(ctx, got), "deleting CR")
			err = c.Get(ctx, key, tc.newObj())
			require.True(t, apierrors.IsNotFound(err), "CR still present after deletion: %v", err)
		})
	}
}

// A changed Secret re-reconciles the configs that refer to it rather than
// waiting out the requeue. FlareSolverr reads only a TLS CA, which nothing
// watched before.
func TestSecretChangeReconcilesTheConfigReferringToIt(t *testing.T) {
	cfg, c := startControlPlane(t, indexersv1alpha1.AddToScheme)
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:     c.Scheme(),
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true)},
		Client:     operator.ClientOptions(),
	})
	require.NoError(t, err)
	rec := &indexers.FlareSolverrReconciler{
		Client: mgr.GetClient(), Recorder: events.NewFakeRecorder(100),
	}
	require.NoError(t, rec.SetupWithManager(mgr))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = mgr.Start(ctx) }()

	app := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(app.Close)
	cr := &indexersv1alpha1.FlareSolverr{ObjectMeta: meta("watched"), Spec: indexersv1alpha1.FlareSolverrSpec{
		Connection: indexersv1alpha1.FlareSolverrConnection{URL: app.URL, TLS: &commonv1alpha1.TLSConfig{
			CASecretRef: commonv1alpha1.SecretKeyRef{Name: "private-ca", Key: "ca.crt"},
		}},
	}}
	require.NoError(t, c.Create(ctx, cr))
	syncedReason := func() string {
		var got indexersv1alpha1.FlareSolverr
		if c.Get(ctx, client.ObjectKeyFromObject(cr), &got) != nil {
			return ""
		}
		for _, cond := range got.Status.Conditions {
			if cond.Type == reconciler.ConditionReady {
				return cond.Reason
			}
		}
		return ""
	}
	require.Eventually(t, func() bool { return syncedReason() == reconciler.ReasonSecretNotFound },
		10*time.Second, 100*time.Millisecond, "the missing CA was never reported")

	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: app.Certificate().Raw})
	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("private-ca"), Data: map[string][]byte{"ca.crt": caPEM},
	}))
	// Well inside the 30-second requeue for a missing Secret.
	require.Eventually(t, func() bool {
		reason := syncedReason()
		return reason != "" && reason != reconciler.ReasonSecretNotFound
	}, 10*time.Second, 100*time.Millisecond, "creating the CA Secret did not re-reconcile the config")
}

// A finalizer genuinely blocks deletion here, so a delete policy that fails to
// clear it would wedge `kubectl delete` rather than passing silently. The
// finalizer handling is shared, so one kind covers it.
func TestDeletePolicyReleasesTheObject(t *testing.T) {
	c := startAPIServerWith(t, transcodev1alpha1.AddToScheme)
	ctx := context.Background()
	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("app-credentials"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	deletePolicy := "Delete"
	cr := &transcodev1alpha1.Tdarr{
		ObjectMeta: meta("tdarr"),
		Spec: transcodev1alpha1.TdarrSpec{
			Connection: appConn(fakeAppServer(t)),
			Reconcile:  &commonv1alpha1.ReconcileConfig{DeletionPolicy: deletePolicy},
		},
	}
	require.NoError(t, c.Create(ctx, cr))
	r := &transcode.TdarrReconciler{Client: c, Recorder: events.NewFakeRecorder(50)}
	req := ctrl.Request{Name: cr.Name, Namespace: cr.Namespace}

	_, err := r.Reconcile(ctx, req)
	require.NoError(t, err, "first reconcile")
	require.NoError(t, c.Get(ctx, req.NamespacedName, cr))
	require.NotEmpty(t, cr.Finalizers, "no finalizer was set, so this test would pass without exercising deletion")
	require.NoError(t, c.Delete(ctx, cr))

	require.Eventually(t, func() bool {
		_, _ = r.Reconcile(ctx, req)
		return apierrors.IsNotFound(c.Get(ctx, req.NamespacedName, &transcodev1alpha1.Tdarr{}))
	}, 30*time.Second, 200*time.Millisecond, "the resource is still present after deletion")
}

// Adding or removing the finalizer leaves the stored spec as the user wrote it.
// An empty list, which here clears the client's tags, is easily lost on the way
// through the Go types.
func TestFinalizerWritesLeaveTheSpecAlone(t *testing.T) {
	c := startAPIServerWith(t, pvrv1alpha1.AddToScheme)
	ctx := context.Background()
	url, _ := fakeDownloadClientServer(t)
	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("app-credentials"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	require.NoError(t, c.Create(ctx, &pvrv1alpha1.Sonarr{
		ObjectMeta: meta("tv"), Spec: pvrv1alpha1.SonarrSpec{Connection: appConn(url), Reconcile: orphan()},
	}))
	dc := &unstructured.Unstructured{Object: map[string]any{
		"apiVersion": "arrchitect.dev/v1alpha1",
		"kind":       "SonarrDownloadClient",
		"metadata":   map[string]any{"name": "qbittorrent", "namespace": "default"},
		"spec": map[string]any{
			"sonarrRef": map[string]any{"name": "tv"}, "deletionPolicy": "Delete",
			"name": "qBittorrent", "implementation": "QBittorrent", "protocol": "torrent",
			"host": "qbittorrent", "port": int64(8080), "tagLabels": []any{},
		},
	}}
	require.NoError(t, c.Create(ctx, dc))
	r := pvr.NewObjectReconciler(pvr.SonarrDownloadClients, c, c, events.NewFakeRecorder(50), nil)
	reconciled := func() *unstructured.Unstructured {
		t.Helper()
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(dc)})
		require.NoError(t, err)
		got := &unstructured.Unstructured{}
		got.SetGroupVersionKind(dc.GroupVersionKind())
		require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(dc), got))
		return got
	}

	got := reconciled()
	require.Equal(t, []string{reconciler.Finalizer}, got.GetFinalizers())
	assert.Equal(t, dc.Object["spec"], got.Object["spec"], "adding the finalizer changed the spec")
	assert.Equal(t, dc.GetGeneration(), got.GetGeneration())

	toOrphan := client.RawPatch(types.MergePatchType, []byte(`{"spec":{"deletionPolicy":"Orphan"}}`))
	require.NoError(t, c.Patch(ctx, dc, toOrphan))
	got = reconciled()
	require.Empty(t, got.GetFinalizers())
	assert.Equal(t, dc.Object["spec"], got.Object["spec"], "removing the finalizer changed the spec")
	assert.Equal(t, dc.GetGeneration(), got.GetGeneration())
}

// An object waiting on its instance is reconciled as soon as the instance
// appears, through the index on the reference, rather than on its next requeue.
func TestInstanceCreationReconcilesItsObjects(t *testing.T) {
	cfg, c := startControlPlane(t, pvrv1alpha1.AddToScheme)
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:     c.Scheme(),
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true)},
		Client:     operator.ClientOptions(),
	})
	require.NoError(t, err)
	rec := pvr.NewObjectReconciler(pvr.SonarrDownloadClients, mgr.GetClient(), nil, events.NewFakeRecorder(100), nil)
	require.NoError(t, rec.SetupWithManager(mgr))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = mgr.Start(ctx) }()

	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("app-credentials"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	dc := &pvrv1alpha1.SonarrDownloadClient{ObjectMeta: meta("tv-qbittorrent"), Spec: pvrv1alpha1.SonarrDownloadClientSpec{
		SonarrRef: commonv1alpha1.LocalObjectReference{Name: "tv"}, DeletionPolicy: "Orphan",
		DownloadClient: commonv1alpha1.DownloadClient{
			Name: "qBittorrent", Protocol: "torrent", Implementation: "QBittorrent", Host: "qbittorrent", Port: 8080,
		},
	}}
	require.NoError(t, c.Create(ctx, dc))
	syncedReason := func() string {
		var got pvrv1alpha1.SonarrDownloadClient
		if c.Get(ctx, client.ObjectKeyFromObject(dc), &got) != nil {
			return ""
		}
		if cond := apimeta.FindStatusCondition(got.Status.Conditions, reconciler.ConditionReady); cond != nil {
			return cond.Reason
		}
		return ""
	}
	require.Eventually(t, func() bool { return syncedReason() == reconciler.ReasonReferenceNotFound },
		10*time.Second, 100*time.Millisecond, "the missing Sonarr was never reported")

	require.NoError(t, c.Create(ctx, &pvrv1alpha1.Sonarr{
		ObjectMeta: meta("tv"), Spec: pvrv1alpha1.SonarrSpec{Connection: appConn(fakeAppServer(t)), Reconcile: orphan()},
	}))
	// Well inside the 30-second requeue for a missing instance.
	require.Eventually(t, func() bool {
		reason := syncedReason()
		return reason != "" && reason != reconciler.ReasonReferenceNotFound
	}, 10*time.Second, 100*time.Millisecond, "creating the Sonarr did not reconcile the download client")
}

// Renaming a resource in Git creates one under the new name and deletes the
// old one. The item stays in the app, and the new resource takes it over at
// once rather than on its next requeue.
func TestRenamedObjectKeepsItsItem(t *testing.T) {
	cfg, c := startControlPlane(t, pvrv1alpha1.AddToScheme)
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:     c.Scheme(),
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true), MaxConcurrentReconciles: 2},
		Client:     operator.ClientOptions(),
	})
	require.NoError(t, err)
	recorder := events.NewFakeRecorder(100)
	rec := pvr.NewObjectReconciler(pvr.SonarrDownloadClients, mgr.GetClient(), mgr.GetAPIReader(), recorder, nil)
	require.NoError(t, rec.SetupWithManager(mgr))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = mgr.Start(ctx) }()

	url, deletes := fakeDownloadClientServer(t)
	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("app-credentials"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	require.NoError(t, c.Create(ctx, &pvrv1alpha1.Sonarr{
		ObjectMeta: meta("tv"), Spec: pvrv1alpha1.SonarrSpec{Connection: appConn(url), Reconcile: orphan()},
	}))
	named := func(name string) *pvrv1alpha1.SonarrDownloadClient {
		return &pvrv1alpha1.SonarrDownloadClient{ObjectMeta: meta(name), Spec: pvrv1alpha1.SonarrDownloadClientSpec{
			SonarrRef: commonv1alpha1.LocalObjectReference{Name: "tv"}, DeletionPolicy: "Delete",
			DownloadClient: commonv1alpha1.DownloadClient{
				Name: "qBittorrent", Protocol: "torrent", Implementation: "QBittorrent", Host: "qbittorrent", Port: 8080,
			},
		}}
	}
	eventually := func(name, reason string, owned ...string) {
		t.Helper()
		require.Eventually(t, func() bool {
			var got pvrv1alpha1.SonarrDownloadClient
			if c.Get(ctx, client.ObjectKeyFromObject(named(name)), &got) != nil {
				return false
			}
			cond := apimeta.FindStatusCondition(got.Status.Conditions, reconciler.ConditionReady)
			return cond != nil && cond.Reason == reason &&
				slices.Equal(owned, got.Status.GetManagedResources()["downloadClients"])
		}, 10*time.Second, 50*time.Millisecond, "%s never reported %s owning %v", name, reason, owned)
	}

	require.NoError(t, c.Create(ctx, named("qbittorrent")))
	eventually("qbittorrent", reconciler.ReasonSynced, "qBittorrent")
	time.Sleep(time.Second) // creation timestamps have a resolution of one second
	require.NoError(t, c.Create(ctx, named("tv-qbittorrent")))
	eventually("tv-qbittorrent", reconciler.ReasonNameConflict)

	require.NoError(t, c.Delete(ctx, named("qbittorrent")))
	eventually("tv-qbittorrent", reconciler.ReasonSynced, "qBittorrent")
	assert.Zero(t, deletes.Load(), "the rename deleted the download client from Sonarr")
	var renamed pvrv1alpha1.SonarrDownloadClient
	require.NoError(t, c.Get(ctx, client.ObjectKeyFromObject(named("tv-qbittorrent")), &renamed))
	assert.Equal(t, []commonv1alpha1.ManagedID{{Name: "qBittorrent", ID: 1}}, renamed.Status.ManagedIDs)

	require.NoError(t, c.Delete(ctx, named("tv-qbittorrent")))
	require.Eventually(t, func() bool { return deletes.Load() == 1 }, 10*time.Second, 50*time.Millisecond,
		"deleting the renamed resource left the download client in Sonarr")
}

// A resource whose reference can't be resolved yet is reconciled as soon as
// the referenced resource appears, and again when that resource's Secret does,
// rather than on its next requeue.
func TestAppRefChangesReconcileTheReferrer(t *testing.T) {
	cfg, c := startControlPlane(t, indexersv1alpha1.AddToScheme, pvrv1alpha1.AddToScheme)
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:     c.Scheme(),
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true)},
		Client:     operator.ClientOptions(),
	})
	require.NoError(t, err)
	rec := &indexers.ProwlarrReconciler{
		Client: mgr.GetClient(), Recorder: events.NewFakeRecorder(100),
	}
	require.NoError(t, rec.SetupWithManager(mgr))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = mgr.Start(ctx) }()

	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("app-credentials"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	prowlarr := &indexersv1alpha1.Prowlarr{ObjectMeta: meta("prowlarr"), Spec: indexersv1alpha1.ProwlarrSpec{
		Connection: appConn(fakeListAppServer(t)),
		Applications: []indexersv1alpha1.ProwlarrApplication{{
			Name: "Sonarr", AppRef: &commonv1alpha1.AppRef{Kind: "Sonarr", Name: "tv"},
		}},
	}}
	require.NoError(t, c.Create(ctx, prowlarr))
	message := func() string {
		var got indexersv1alpha1.Prowlarr
		if c.Get(ctx, client.ObjectKeyFromObject(prowlarr), &got) != nil {
			return ""
		}
		if cond := apimeta.FindStatusCondition(got.Status.Conditions, reconciler.ConditionReady); cond != nil {
			return cond.Message
		}
		return ""
	}
	require.Eventually(t, func() bool { return strings.Contains(message(), `Sonarr "tv" not found`) },
		10*time.Second, 100*time.Millisecond, "the missing Sonarr was never reported: %s", message())

	require.NoError(t, c.Create(ctx, &pvrv1alpha1.Sonarr{ObjectMeta: meta("tv"), Spec: pvrv1alpha1.SonarrSpec{
		Connection: commonv1alpha1.AppConnection{URL: "http://sonarr:8989",
			APIKeySecretRef: commonv1alpha1.SecretKeyRef{Name: "sonarr-key", Key: "api-key"}},
		Reconcile: orphan(),
	}}))
	require.Eventually(t, func() bool { return strings.Contains(message(), `secret "sonarr-key" not found`) },
		10*time.Second, 100*time.Millisecond, "creating the Sonarr did not reconcile the Prowlarr")

	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("sonarr-key"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	require.Eventually(t, func() bool {
		m := message()
		return m != "" && !strings.Contains(m, "sonarr-key")
	}, 10*time.Second, 100*time.Millisecond, "creating the Sonarr's Secret did not reconcile the Prowlarr")
}

// Controllers that refer to one kind share its index by Secret name: Sonarr's
// own controller indexes Sonarrs, and so do Prowlarr's and Seerr's, through
// their appRefs. The cache refuses a second index of one name on one kind.
func TestControllersShareAKindsSecretIndex(t *testing.T) {
	cfg, c := startControlPlane(t, indexersv1alpha1.AddToScheme, pvrv1alpha1.AddToScheme, requestsv1alpha1.AddToScheme,
		mediaserversv1alpha1.AddToScheme)
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:     c.Scheme(),
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true)},
		Client:     operator.ClientOptions(),
	})
	require.NoError(t, err)
	recorder := events.NewFakeRecorder(100)

	require.NoError(t, (&pvr.SonarrReconciler{Client: mgr.GetClient(), Recorder: recorder}).SetupWithManager(mgr))
	require.NoError(t, (&indexers.ProwlarrReconciler{Client: mgr.GetClient(), Recorder: recorder}).SetupWithManager(mgr))
	require.NoError(t, (&requests.SeerrReconciler{Client: mgr.GetClient(), Recorder: recorder}).SetupWithManager(mgr))
}

func TestNotificationAppRefChangesReconcileTheSonarr(t *testing.T) {
	cfg, c := startControlPlane(t, pvrv1alpha1.AddToScheme, mediaserversv1alpha1.AddToScheme)
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:     c.Scheme(),
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true)},
		Client:     operator.ClientOptions(),
	})
	require.NoError(t, err)
	rec := &pvr.SonarrReconciler{Client: mgr.GetClient(), Recorder: events.NewFakeRecorder(100)}
	require.NoError(t, rec.SetupWithManager(mgr))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = mgr.Start(ctx) }()

	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("app-credentials"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	sonarr := &pvrv1alpha1.Sonarr{ObjectMeta: meta("sonarr"), Spec: pvrv1alpha1.SonarrSpec{
		Connection: appConn(fakeListAppServer(t)), Reconcile: orphan(),
		Notifications: []pvrv1alpha1.SonarrNotification{{
			Name: "Jellyfin", AppRef: &commonv1alpha1.AppRef{Kind: "Jellyfin", Name: "jf"},
		}},
	}}
	require.NoError(t, c.Create(ctx, sonarr))
	message := func() string {
		var got pvrv1alpha1.Sonarr
		if c.Get(ctx, client.ObjectKeyFromObject(sonarr), &got) != nil {
			return ""
		}
		if cond := apimeta.FindStatusCondition(got.Status.Conditions, reconciler.ConditionReady); cond != nil {
			return cond.Message
		}
		return ""
	}
	require.Eventually(t, func() bool { return strings.Contains(message(), `Jellyfin "jf" not found`) },
		10*time.Second, 100*time.Millisecond, "the missing Jellyfin was never reported: %s", message())

	jellyfin := &mediaserversv1alpha1.Jellyfin{ObjectMeta: meta("jf"), Spec: mediaserversv1alpha1.JellyfinSpec{
		Connection: mediaserversv1alpha1.JellyfinConnection{URL: "http://jellyfin:8096"},
		AdminUser: mediaserversv1alpha1.JellyfinAdminUser{
			UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "jf-admin", Key: "username"},
			PasswordSecretRef: commonv1alpha1.SecretKeyRef{Name: "jf-admin", Key: "password"},
		},
		Reconcile: orphan(),
	}}
	require.NoError(t, c.Create(ctx, jellyfin))
	require.Eventually(t, func() bool { return strings.Contains(message(), `Jellyfin "jf" sets no API key Secret`) },
		10*time.Second, 100*time.Millisecond, "creating the Jellyfin did not reconcile the Sonarr: %s", message())

	jellyfin.Spec.Connection.APIKeySecretRef = &commonv1alpha1.SecretKeyRef{Name: "jf-key", Key: "api-key"}
	require.NoError(t, c.Update(ctx, jellyfin))
	require.Eventually(t, func() bool { return strings.Contains(message(), `secret "jf-key" not found`) },
		10*time.Second, 100*time.Millisecond, "giving the Jellyfin a key did not reconcile the Sonarr: %s", message())

	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("jf-key"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	require.Eventually(t, func() bool {
		m := message()
		return m != "" && !strings.Contains(m, "jf-key")
	}, 10*time.Second, 100*time.Millisecond, "creating the Jellyfin's Secret did not reconcile the Sonarr: %s", message())
}

func TestBazarrJellyfinAppRefChangesReconcileTheBazarr(t *testing.T) {
	cfg, c := startControlPlane(t, subtitlesv1alpha1.AddToScheme, mediaserversv1alpha1.AddToScheme)
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:     c.Scheme(),
		Metrics:    metricsserver.Options{BindAddress: "0"},
		Controller: config.Controller{SkipNameValidation: new(true)},
		Client:     operator.ClientOptions(),
	})
	require.NoError(t, err)
	rec := &subtitles.BazarrReconciler{
		Client: mgr.GetClient(), Recorder: events.NewFakeRecorder(100),
	}
	require.NoError(t, rec.SetupWithManager(mgr))
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = mgr.Start(ctx) }()

	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("app-credentials"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	bazarr := &subtitlesv1alpha1.Bazarr{ObjectMeta: meta("bazarr"), Spec: subtitlesv1alpha1.BazarrSpec{
		Connection: appConn(fakeAppServer(t)), Reconcile: orphan(),
		Jellyfin: &subtitlesv1alpha1.BazarrJellyfin{AppRef: &commonv1alpha1.AppRef{Kind: "Jellyfin", Name: "jf"}},
	}}
	require.NoError(t, c.Create(ctx, bazarr))
	message := func() string {
		var got subtitlesv1alpha1.Bazarr
		if c.Get(ctx, client.ObjectKeyFromObject(bazarr), &got) != nil {
			return ""
		}
		if cond := apimeta.FindStatusCondition(got.Status.Conditions, reconciler.ConditionReady); cond != nil {
			return cond.Message
		}
		return ""
	}
	require.Eventually(t, func() bool { return strings.Contains(message(), `Jellyfin "jf" not found`) },
		10*time.Second, 100*time.Millisecond, "the missing Jellyfin was never reported: %s", message())

	jellyfin := &mediaserversv1alpha1.Jellyfin{ObjectMeta: meta("jf"), Spec: mediaserversv1alpha1.JellyfinSpec{
		Connection: mediaserversv1alpha1.JellyfinConnection{URL: "http://jellyfin:8096"},
		AdminUser: mediaserversv1alpha1.JellyfinAdminUser{
			UsernameSecretRef: commonv1alpha1.SecretKeyRef{Name: "jf-admin", Key: "username"},
			PasswordSecretRef: commonv1alpha1.SecretKeyRef{Name: "jf-admin", Key: "password"},
		},
		Reconcile: orphan(),
	}}
	require.NoError(t, c.Create(ctx, jellyfin))
	require.Eventually(t, func() bool { return strings.Contains(message(), `Jellyfin "jf" sets no API key Secret`) },
		10*time.Second, 100*time.Millisecond, "creating the Jellyfin did not reconcile the Bazarr: %s", message())

	jellyfin.Spec.Connection.APIKeySecretRef = &commonv1alpha1.SecretKeyRef{Name: "jf-key", Key: "api-key"}
	require.NoError(t, c.Update(ctx, jellyfin))
	require.Eventually(t, func() bool { return strings.Contains(message(), `secret "jf-key" not found`) },
		10*time.Second, 100*time.Millisecond, "giving the Jellyfin a key did not reconcile the Bazarr: %s", message())

	require.NoError(t, c.Create(ctx, &corev1.Secret{
		ObjectMeta: meta("jf-key"), Data: map[string][]byte{"api-key": []byte("k")},
	}))
	require.Eventually(t, func() bool {
		m := message()
		return m != "" && !strings.Contains(m, "jf-key")
	}, 10*time.Second, 100*time.Millisecond, "creating the Jellyfin's Secret did not reconcile the Bazarr: %s", message())
}

// One stored resource the operator can't decode keeps every controller from
// starting, so the pod must not read as ready. A replica waiting on the leader
// must.
func TestReadyOnceEveryStoredResourceLoads(t *testing.T) {
	cfg, c := startControlPlane(t, indexersv1alpha1.AddToScheme)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	crd := &unstructured.Unstructured{}
	crd.SetAPIVersion("apiextensions.k8s.io/v1")
	crd.SetKind("CustomResourceDefinition")
	crd.SetName("flaresolverrs.arrchitect.dev")
	require.NoError(t, c.Patch(ctx, crd, client.RawPatch(types.JSONPatchType, []byte(`[{"op": "replace",
		"path": "/spec/versions/0/schema/openAPIV3Schema/properties/spec",
		"value": {"type": "object", "x-kubernetes-preserve-unknown-fields": true}}]`))), "loosening the CRD")

	stored := &unstructured.Unstructured{}
	stored.SetAPIVersion("arrchitect.dev/v1alpha1")
	stored.SetKind("FlareSolverr")
	stored.SetName("old-shape")
	stored.SetNamespace("default")
	require.NoError(t, unstructured.SetNestedField(stored.Object, int64(8191), "spec", "connection", "url"))
	require.Eventually(t, func() bool { return c.Create(ctx, stored.DeepCopy()) == nil },
		10*time.Second, 100*time.Millisecond, "the loosened CRD never accepted the resource")

	require.NoError(t, c.Create(ctx, &coordinationv1.Lease{
		ObjectMeta: meta("arrchitect"),
		Spec: coordinationv1.LeaseSpec{
			HolderIdentity: new("another-replica"), LeaseDurationSeconds: new(int32(3600)),
			AcquireTime: new(metav1.NowMicro()), RenewTime: new(metav1.NowMicro()),
		},
	}))
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:                  c.Scheme(),
		Metrics:                 metricsserver.Options{BindAddress: "0"},
		Controller:              config.Controller{SkipNameValidation: new(true)},
		Client:                  operator.ClientOptions(),
		LeaderElection:          true,
		LeaderElectionID:        "arrchitect",
		LeaderElectionNamespace: "default",
	})
	require.NoError(t, err)
	rec := &indexers.FlareSolverrReconciler{Client: mgr.GetClient(), Recorder: events.NewFakeRecorder(100)}
	require.NoError(t, rec.SetupWithManager(mgr))
	go func() { _ = mgr.Start(ctx) }()

	ready := func() error {
		return operator.CacheSynced(mgr.GetCache())(httptest.NewRequest(http.MethodGet, "/readyz", nil))
	}
	require.Never(t, func() bool { return ready() == nil }, 3*time.Second, 100*time.Millisecond,
		"ready with a stored resource it can't decode")

	require.NoError(t, c.Patch(ctx, stored, client.RawPatch(types.MergePatchType,
		[]byte(`{"spec": {"connection": {"url": "http://flaresolverr:8191"}}}`))), "correcting the resource")
	require.Eventually(t, func() bool { return ready() == nil }, 30*time.Second, 100*time.Millisecond,
		"not ready after the resource was corrected")
	select {
	case <-mgr.Elected():
		require.Fail(t, "the replica took a lease another one holds")
	default:
	}
}

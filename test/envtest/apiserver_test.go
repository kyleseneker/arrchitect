// Package envtest runs the CRDs, samples and controllers against a real
// kube-apiserver. Schema mistakes, status subresource writes and finalizers are
// invisible to unit tests, which never talk to an API server.
//
// Skipped unless KUBEBUILDER_ASSETS is set, which `make test` does.
package envtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	"github.com/kyleseneker/arrchitect/internal/testnet"
)

// startControlPlane boots one control plane for a set of API groups, so a table
// of kinds does not pay for a control plane each.
func startControlPlane(t *testing.T, adders ...func(*runtime.Scheme) error) (*rest.Config, client.Client) {
	t.Helper()
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		t.Skip("KUBEBUILDER_ASSETS unset; run via `make test`")
	}

	env := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "config", "crd", "bases")},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := env.Start()
	require.NoError(t, err, "starting control plane")
	t.Cleanup(func() { _ = env.Stop() })

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme), "client-go scheme")
	for _, add := range adders {
		require.NoError(t, add(scheme), "registering scheme")
	}
	c, err := client.New(cfg, client.Options{Scheme: scheme})
	require.NoError(t, err, "building client")
	return cfg, c
}

func startAPIServerWith(t *testing.T, adders ...func(*runtime.Scheme) error) client.Client {
	t.Helper()
	_, c := startControlPlane(t, adders...)
	return c
}

// fakeAppServer answers every request with a JSON body, on a routable address
// because the HTTP client refuses to dial loopback.
func fakeAppServer(t *testing.T) string {
	t.Helper()
	return serveApp(t, func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	})
}

// fakeListAppServer answers as a PVR-style API with nothing configured: an
// empty list for each collection, and the created item for each write.
func fakeListAppServer(t *testing.T) string {
	t.Helper()
	return serveApp(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/system/status"):
			_ = json.NewEncoder(w).Encode(map[string]any{"version": "1.0.0"})
		case r.Method == http.MethodGet:
			_ = json.NewEncoder(w).Encode([]any{})
		default:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body == nil {
				body = map[string]any{}
			}
			body["id"] = 1
			_ = json.NewEncoder(w).Encode(body)
		}
	})
}

// fakeDownloadClientServer answers as a Sonarr that keeps its download clients,
// and counts the ones deleted.
func fakeDownloadClientServer(t *testing.T) (string, *atomic.Int32) {
	t.Helper()
	const path = "/api/v3/downloadclient"
	var mu sync.Mutex
	deletes, clients, lastID := &atomic.Int32{}, []map[string]any{}, 0
	return serveApp(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch {
		case strings.HasSuffix(r.URL.Path, "/system/status"):
			_ = json.NewEncoder(w).Encode(map[string]any{"version": "4.0.0"})
		case r.Method == http.MethodGet && r.URL.Path == path:
			_ = json.NewEncoder(w).Encode(clients)
		case r.Method == http.MethodPost && r.URL.Path == path:
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			lastID++
			body["id"] = lastID
			clients = append(clients, body)
			_ = json.NewEncoder(w).Encode(body)
		case r.Method == http.MethodDelete:
			deletes.Add(1)
			clients = slices.DeleteFunc(clients, func(c map[string]any) bool {
				return fmt.Sprintf("%s/%v", path, c["id"]) == r.URL.Path
			})
		default:
			_ = json.NewEncoder(w).Encode([]any{})
		}
	}), deletes
}

func serveApp(t *testing.T, handle http.HandlerFunc) string {
	t.Helper()
	srv := testnet.Serve(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		handle(w, r)
	}))
	return srv.URL
}

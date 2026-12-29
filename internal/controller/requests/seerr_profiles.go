package requests

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	requestsv1alpha1 "github.com/kyleseneker/arrchitect/api/requests/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

// Names survive a database rebuild; numeric profile IDs do not. Resolve before
// writing Seerr settings, and leave its existing connection intact on failure.
// The lookup goes to the Sonarr or Radarr itself, with tlsSpec's settings.
func (r *SeerrReconciler) resolvedServicePayload(
	ctx context.Context, namespace, kind string, svc *requestsv1alpha1.SeerrServiceConnection,
	tlsSpec *commonv1alpha1.TLSConfig, apiKey string,
) (map[string]any, error) {
	payload := buildServicePayload(svc, apiKey)
	var anime, base string
	if svc.ActiveAnimeProfileName != nil {
		if anime = *svc.ActiveAnimeProfileName; anime == "" {
			payload["activeAnimeProfileId"] = nil
		}
	}
	if svc.BaseURL != nil {
		base = strings.Trim(*svc.BaseURL, "/")
	}
	if svc.ActiveProfileName == "" && anime == "" {
		return payload, nil
	}
	if svc.Port < 1 || svc.Port > 65535 {
		return nil, failure.InvalidConfig.Errorf("a valid service port is required for profile name resolution")
	}
	scheme := "http"
	if svc.UseSSL != nil && *svc.UseSSL {
		scheme = "https"
	}
	endpoint := url.URL{Scheme: scheme, Host: net.JoinHostPort(svc.Host, strconv.Itoa(int(svc.Port))), Path: "/" + base}
	hc, err := reconciler.Dial(ctx, r.Client, namespace, reconciler.Endpoint{
		App: kind, URL: endpoint.String(), TLS: tlsSpec, Auth: httpapi.AuthAPIKey, Options: []httpapi.HTTPClientOption{httpapi.WithAPIKey(apiKey)},
	})
	if err != nil {
		return nil, err
	}
	profiles, err := engine.FetchNamedIDs(ctx, hc, "/api/v3/qualityprofile", "name")
	if err != nil {
		return nil, err
	}
	for field, name := range map[string]string{"activeProfile": svc.ActiveProfileName, "activeAnimeProfile": anime} {
		if name == "" {
			continue
		}
		id, err := profiles.Resolve(name)
		if err != nil {
			return nil, fmt.Errorf("%sName: %w", field, err)
		}
		payload[field+"Id"] = id
	}
	return payload, nil
}

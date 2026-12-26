// Package pvr holds the Sonarr, Radarr, Lidarr and Readarr controllers, those
// for the indexers and download clients defined apart from them, and the sync
// the four apps share: each app's definition, the payloads for each kind, and
// the stages they are written in.
package pvr

import (
	"context"

	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/controller/appref"
	"github.com/kyleseneker/arrchitect/internal/controller/reconciler"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
)

type LidarrReconciler struct {
	client.Client
	APIReader client.Reader
	Recorder  events.EventRecorder
	Apps      appref.Apps
}

// +kubebuilder:rbac:groups=arrchitect.dev,resources=lidarrs,verbs=get;list;watch;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=lidarrs/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=arrchitect.dev,resources=lidarrs/finalizers,verbs=update
// +kubebuilder:rbac:groups=arrchitect.dev,resources=jellyfins;plexes,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch

func (r *LidarrReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	return r.integration().Reconcile(ctx, r.Client, r.APIReader, r.Recorder, req)
}

func (r *LidarrReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return r.integration().SetupWithManager(mgr, r.Apps, r)
}

func (r *LidarrReconciler) integration() reconciler.Integration[*pvrv1alpha1.Lidarr, *httpapi.HTTPClient] {
	in := pvrIntegration(r.Client, r.Apps, Lidarr, func(config *pvrv1alpha1.Lidarr) pvrConfig {
		s := config.Spec
		return pvrConfig{spec: s, connection: s.Connection, options: Options{
			RootFolders:        rootFolders(s.RootFolders, func(rf pvrv1alpha1.LidarrRootFolder) RootFolder { return RootFolder(rf) }),
			RemotePathMappings: s.RemotePathMappings,
			QualityProfiles:    s.QualityProfiles,
			CustomFormats:      s.CustomFormats,
			Tags:               s.Tags,
			Notifications: notifications(s.Notifications, func(n pvrv1alpha1.LidarrNotification) (commonv1alpha1.Notification, *commonv1alpha1.AppRef) {
				return n.Notification, n.AppRef
			}),
			ImportLists:            importLists(Lidarr, s.ImportLists, func(il pvrv1alpha1.LidarrImportList) commonv1alpha1.ImportList { return il.ImportList }),
			QualityDefinitions:     s.QualityDefinitions,
			MetadataConsumers:      s.MetadataConsumers,
			AutoTags:               s.AutoTags,
			DelayProfiles:          s.DelayProfiles,
			ReleaseProfiles:        unnamedReleaseProfiles(s.ReleaseProfiles),
			LidarrMetadataProfiles: s.MetadataProfiles,
		}}
	})
	in.New = func() *pvrv1alpha1.Lidarr { return &pvrv1alpha1.Lidarr{} }
	in.NewList = func() client.ObjectList { return &pvrv1alpha1.LidarrList{} }
	in.RefKinds = []string{"Jellyfin", "Plex"}
	return in
}

// lidarrInstance reads the Lidarr an object names.
func lidarrInstance(ctx context.Context, c client.Client, namespace string, ref commonv1alpha1.LocalObjectReference) (pvrInstance, error) {
	var lidarr pvrv1alpha1.Lidarr
	if err := c.Get(ctx, types.NamespacedName{Namespace: namespace, Name: ref.Name}, &lidarr); err != nil {
		return pvrInstance{}, err
	}
	return pvrInstance{connection: lidarr.Spec.Connection, policy: lidarr.Spec.Reconcile}, nil
}

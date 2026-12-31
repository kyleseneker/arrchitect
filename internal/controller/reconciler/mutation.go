package reconciler

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/kyleseneker/arrchitect/internal/engine"
)

type mutationReport struct {
	ctx   context.Context
	obj   ConfigResource
	items []string
}

func (r *mutationReport) record(m engine.Mutation) {
	log.FromContext(r.ctx).Info("Application configuration write accepted",
		"resource", r.obj.GetNamespace()+"/"+r.obj.GetName(), "generation", r.obj.GetGeneration(),
		"operation", m.Operation, "type", m.Type, "name", m.Name,
		"changedPaths", m.ChangedPaths, "detailsOmitted", m.DetailsOmitted)
	r.items = append(r.items, m.Operation+" "+m.Type+"("+m.Name+")")
}

func (r *mutationReport) emit(recorder events.EventRecorder) {
	if recorder == nil || len(r.items) == 0 {
		return
	}
	lead := fmt.Sprintf("App accepted configuration writes for generation %d: ", r.obj.GetGeneration())
	recorder.Eventf(r.obj, nil, corev1.EventTypeNormal, "AppConfigurationChanged", "Apply", "%s",
		itemsNote(lead, r.items, "; "))
}

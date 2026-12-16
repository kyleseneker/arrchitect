package reconciler

import (
	"context"
	"fmt"
	"strings"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/kyleseneker/arrchitect/internal/engine"
)

func mutationReporter(ctx context.Context, recorder events.EventRecorder, obj ConfigResource) func(engine.Mutation) {
	resource := obj.GetNamespace() + "/" + obj.GetName()
	generation := obj.GetGeneration()
	return func(m engine.Mutation) {
		log.FromContext(ctx).Info("Application configuration write accepted", "resource", resource,
			"operation", m.Operation, "changedPaths", m.ChangedPaths, "generation", generation, "detailsOmitted", m.DetailsOmitted)
		if recorder != nil {
			recorder.Eventf(obj, nil, corev1.EventTypeNormal, "AppConfigurationChanged", "Apply", "%s", mutationNote(m, generation))
		}
	}
}

const maxMutationNoteBytes = 1024

func mutationNote(m engine.Mutation, generation int64) string {
	const omitted = " Some details omitted; see operator logs for reported paths."
	note := fmt.Sprintf("App accepted configuration %s for generation %d.", m.Operation, generation)
	paths := m.ChangedPaths[:min(3, len(m.ChangedPaths))]
	for i := len(paths); i > 0; i-- {
		fields := " Paths: " + strings.Join(paths[:i], ", ") + "."
		if len(note)+len(fields)+len(omitted) <= maxMutationNoteBytes {
			note += fields
			if m.DetailsOmitted || i < len(m.ChangedPaths) {
				note += omitted
			}
			return note
		}
	}
	if m.DetailsOmitted || len(m.ChangedPaths) > 0 {
		note += omitted
	}
	return note
}

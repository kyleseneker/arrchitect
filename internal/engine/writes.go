package engine

import (
	common "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
	"github.com/kyleseneker/arrchitect/internal/jsondiff"
	"github.com/kyleseneker/arrchitect/internal/metrics"
)

// Writes gates the writes an integration sends through its own client on the
// drift policy. Enforce mode sends each write and counts it in
// drift_corrected_total; observe mode sends nothing and records the difference
// in drift_observed_total instead. The zero value enforces.
type Writes struct {
	// App is the metrics label for the target app.
	App string
	// Observe records differences instead of writing them.
	Observe bool

	// OnMutation runs only after a successful app write.
	OnMutation func(Mutation)

	secretFields map[string]bool
	drift        []string
	differences  []common.Difference
	truncated    bool
}

// Apply sends write, or in observe mode records the difference it would have
// corrected.
func (w *Writes) Apply(kind, name string, write func() error) error {
	return w.ApplyChange(Change{Kind: kind, Name: name}, write)
}

// ApplyChange gates a described write through the same path as a batch.
func (w *Writes) ApplyChange(change Change, write func() error) error {
	return w.ApplyBatch([]Change{change}, write)
}

// ApplyPatch describes only the fields present in a partial-update payload.
// Its caller has already decided to write, even if no fields are reportable.
func (w *Writes) ApplyPatch(kind, name string, current, patch map[string]any, write func() error) error {
	return w.ApplyChange(Describe(kind, name, Update, projectCurrent(current, patch), patch, false), write)
}

func projectCurrent(current, patch map[string]any) map[string]any {
	before := make(map[string]any, len(patch))
	for key, desired := range patch {
		live, ok := current[key]
		if !ok {
			continue
		}
		if nested, ok := desired.(map[string]any); ok {
			if liveMap, ok := live.(map[string]any); ok {
				live = projectCurrent(liveMap, nested)
			}
		}
		before[key] = live
	}
	return before
}

// Prune deletes what owned.Prune would, or in observe mode records each item it
// would delete as a difference.
func (w *Writes) Prune(owned *Ownership, kind string, declared, existing []string, remove func(name string) error) error {
	if !w.Observe {
		return owned.Prune(kind, declared, existing, func(name string) error {
			if err := remove(name); err != nil {
				return err
			}
			w.emit(Change{Kind: kind, Name: name, Operation: Delete})
			return nil
		})
	}
	for _, name := range owned.Candidates(kind, declared, existing) {
		w.recordChange(Change{Kind: kind, Name: name, Operation: Delete})
	}
	return nil
}

// PruneOwned deletes what owned.PruneOwned would, or in observe mode records
// each item it would delete as a difference, under the name label gives it.
func (w *Writes) PruneOwned(owned *Ownership, kind string, names []string, label func(string) string, remove func(name string) error) error {
	if !w.Observe {
		return owned.PruneOwned(kind, names, func(name string) error {
			if err := remove(name); err != nil {
				return err
			}
			w.emit(Change{Kind: kind, Name: label(name), Operation: Delete})
			return nil
		})
	}
	for _, name := range owned.owned(kind, nil, names) {
		w.recordChange(Change{Kind: kind, Name: label(name), Operation: Delete})
	}
	return nil
}

// ApplyBatch sends one write that carries several changes, such as a settings
// form that saves many keys at once, counting or recording each change.
func (w *Writes) ApplyBatch(changes []Change, write func() error) error {
	if len(changes) == 0 {
		return nil
	}
	if w.Observe {
		for _, c := range changes {
			w.recordChange(c)
		}
		return nil
	}
	if err := write(); err != nil {
		return err
	}
	for _, c := range changes {
		metrics.DriftCorrectedTotal.WithLabelValues(w.App, c.Kind, c.Name).Inc()
		w.emit(c)
	}
	return nil
}

func (w *Writes) emit(c Change) {
	if w.OnMutation != nil {
		w.OnMutation(w.protect(c).mutation())
	}
}

// RecordDrift records a difference observe mode found without a write to
// withhold, such as one that depends on a resource observe did not create.
func (w *Writes) RecordDrift(kind, name string) {
	w.recordChange(Change{Kind: kind, Name: name})
}

func (w *Writes) recordChange(change Change) {
	metrics.DriftObservedTotal.WithLabelValues(w.App, change.Kind, change.Name).Inc()
	w.drift = append(w.drift, summaryName(change.Kind)+"("+summaryName(change.Name)+")")
	w.plan(w.protect(change))
}

// Sync sends write, with desired merged over current, when the two differ in
// the fields desired sets. A nil current is an item the app doesn't have yet.
func (w *Writes) Sync(kind, name string, current map[string]any, desired any, write func(merged map[string]any) error) error {
	out, err := jsondiff.MergeDesired(current, desired)
	if err != nil {
		return err
	}
	if current != nil && !out.Changed {
		return nil
	}
	op := Update
	if current == nil {
		op = Create
	}
	return w.ApplyChange(Describe(kind, name, op, current, out.Merged, false), func() error { return write(out.Merged) })
}

// Drift lists the differences observe mode recorded, as kind(name).
func (w *Writes) Drift() []string {
	return w.drift
}

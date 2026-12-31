package reconciler

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kyleseneker/arrchitect/internal/engine"
	"github.com/kyleseneker/arrchitect/internal/metrics"
	"github.com/kyleseneker/arrchitect/internal/secrets"
)

// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch

// state is how a pass ended, as its conditions say it.
type state struct {
	ready   bool
	reason  string
	message string
	stalled bool
	// compared is set when an observe pass compared the app with the
	// resource, and drift lists what differs.
	compared bool
	drift    []string
}

// failedState is the state of a pass that failed with errs, which takes its
// reason from out. An observe pass that failed says so.
func failedState(out outcome, errs []error, observing bool) state {
	messages := make([]string, 0, len(errs))
	for _, err := range errs {
		messages = append(messages, err.Error())
	}
	message := listed(messages, "; ")
	if observing {
		message = "observation failed: " + message
	}
	return state{reason: out.reason, message: message, stalled: out.stalled}
}

// passState is the state of a pass that ran without failing: the items it
// brought in line, or what observe mode found differing.
func passState(observe bool, synced, drift []string) state {
	switch {
	case observe && len(drift) > 0:
		return state{ready: true, reason: ReasonObserved, compared: true, drift: drift,
			message: "observed differences without writing to the app; the Drifted condition lists them"}
	case observe:
		return state{ready: true, reason: ReasonObserved, compared: true,
			message: "observable configuration matches; no application writes performed"}
	case len(synced) > 0:
		return state{ready: true, reason: ReasonSynced, message: "synced: " + listed(synced, ", ")}
	default:
		return state{ready: true, reason: ReasonSynced, message: "all configuration sections synced"}
	}
}

// maxListed caps how many items a status message names, which also keeps a
// pass with many failures inside a condition message's 32 KiB.
const maxListed = 10

// listed joins the distinct items with sep, naming at most maxListed.
func listed(items []string, sep string) string {
	var unique []string
	for _, item := range items {
		if !slices.Contains(unique, item) {
			unique = append(unique, item)
		}
	}
	if len(unique) <= maxListed {
		return strings.Join(unique, sep)
	}
	return fmt.Sprintf("%s and %d more", strings.Join(unique[:maxListed], sep), len(unique)-maxListed)
}

// record writes st to obj's status and records changes of Ready and Drifted as
// events. A resource deleted mid-pass gets neither.
// Ready says whether the operator did what the resource asks, and is the
// summary GitOps tools read. Stalled marks a failure no retry fixes. Drifted,
// set only in observe mode, says whether the app differs from the resource.
func record(ctx context.Context, c client.Client, recorder events.EventRecorder, obj ConfigResource, st state, observe bool) error {
	cs := obj.GetConfigStatus()
	status := metav1.ConditionFalse
	if st.ready {
		status = metav1.ConditionTrue
		now := metav1.Now()
		cs.LastSyncTime = &now
	}
	generation := obj.GetGeneration()
	conditions := &cs.Conditions
	readyBefore := findCondition(*conditions, ConditionReady)
	driftedBefore := findCondition(*conditions, ConditionDrifted)
	meta.RemoveStatusCondition(conditions, conditionSyncedRemoved)
	setCondition(conditions, generation, ConditionReady, status, st.reason, st.message)
	if st.stalled {
		setCondition(conditions, generation, ConditionStalled, metav1.ConditionTrue, st.reason, st.message)
	} else {
		meta.RemoveStatusCondition(conditions, ConditionStalled)
	}
	setDrifted(conditions, generation, st, observe)
	driftedAfter := findCondition(*conditions, ConditionDrifted)
	cs.ObservedGeneration = generation
	recordReady(obj, st.ready)
	recordManaged(obj)
	err := writeStatus(ctx, c, obj)
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	emitTransition(recorder, obj, readyBefore, st.ready, st.reason)
	emitDrift(recorder, obj, driftedBefore, driftedAfter)
	return nil
}

// setDrifted sets Drifted from an observe pass that compared the app with the
// resource. A failed observe pass leaves it as it was, and outside observe
// mode it is removed.
func setDrifted(conditions *[]metav1.Condition, generation int64, st state, observe bool) {
	switch {
	case !observe:
		meta.RemoveStatusCondition(conditions, ConditionDrifted)
	case !st.compared:
	case len(st.drift) > 0:
		setCondition(conditions, generation, ConditionDrifted, metav1.ConditionTrue, ReasonDriftDetected,
			"differs: "+listed(st.drift, ", "))
	default:
		setCondition(conditions, generation, ConditionDrifted, metav1.ConditionFalse, ReasonNoDriftDetected,
			"observable configuration matches")
	}
}

// findCondition returns a copy of the condition of type t, or nil.
func findCondition(conditions []metav1.Condition, t string) *metav1.Condition {
	if c := meta.FindStatusCondition(conditions, t); c != nil {
		return c.DeepCopy()
	}
	return nil
}

// statusWriteTimeout bounds a status write, which runs on after its reconcile
// is cancelled.
const statusWriteTimeout = 10 * time.Second

// writeStatus replaces obj's status with a JSON patch. The patch carries no
// resourceVersion, so a spec edit mid-pass can't conflict with it, but it
// tests the UID, so a resource deleted and created again mid-pass never gets
// the old one's status and ownership. The write outlives a reconcile cancelled
// mid-pass, which would otherwise lose the ownership the pass recorded.
func writeStatus(ctx context.Context, c client.Client, obj client.Object) error {
	doc, err := json.Marshal(obj)
	if err != nil {
		return err
	}
	var fields struct {
		Status json.RawMessage `json:"status"`
	}
	if err := json.Unmarshal(doc, &fields); err != nil {
		return err
	}
	ops := []map[string]any{{"op": "add", "path": "/status", "value": fields.Status}}
	if uid := obj.GetUID(); uid != "" {
		ops = append([]map[string]any{{"op": "test", "path": "/metadata/uid", "value": uid}}, ops...)
	}
	patch, err := json.Marshal(ops)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), statusWriteTimeout)
	defer cancel()
	return c.Status().Patch(ctx, obj, client.RawPatch(types.JSONPatchType, patch))
}

// recordManaged sets the managed_resources series from the ownership obj's
// status records, on every status write, so they survive an operator restart
// while the app is out of reach.
func recordManaged(obj ConfigResource) {
	labels := resourceLabels(obj.GetNamespace(), obj.GetName(), obj)
	metrics.ManagedResources.DeletePartialMatch(labels)
	for resourceType, names := range obj.GetConfigStatus().GetManagedResources() {
		if len(names) > 0 {
			metrics.ManagedResources.WithLabelValues(labels["kind"], labels["namespace"], labels["name"], resourceType).Set(float64(len(names)))
		}
	}
}

func recordReady(obj ConfigResource, ready bool) {
	v := 0.0
	if ready {
		v = 1.0
	}
	metrics.ResourceReady.WithLabelValues(kindOf(obj), obj.GetNamespace(), obj.GetName()).Set(v)
}

// resourceLabels identifies a resource in metrics.
func resourceLabels(namespace, name string, obj ConfigResource) prometheus.Labels {
	return prometheus.Labels{"kind": kindOf(obj), "namespace": namespace, "name": name}
}

// kindOf names obj's kind. TypeMeta is cleared on typed objects after a client
// round-trip, so the Go type names it.
func kindOf(obj client.Object) string {
	return reflect.TypeOf(obj).Elem().Name()
}

// forgetDeleted is client.IgnoreNotFound for a reconcile's first read. A
// resource that is gone also loses its metric series, so an alert on a deleted
// resource clears, and the state kept for it between passes.
func forgetDeleted(obj ConfigResource, key types.NamespacedName, err error) error {
	if apierrors.IsNotFound(err) {
		metrics.ResourceReady.DeleteLabelValues(kindOf(obj), key.Namespace, key.Name)
		metrics.ManagedResources.DeletePartialMatch(resourceLabels(key.Namespace, key.Name, obj))
		obj.SetNamespace(key.Namespace)
		obj.SetName(key.Name)
		forgetOwnership(obj)
		secrets.ForgetSecrets(ownerPrefix(obj))
	}
	return client.IgnoreNotFound(err)
}

// transitionNotes say in a fixed sentence what each reason means. An event
// can reach readers who can't read the resource, such as an event exporter,
// so the app's own words stay in the Ready condition.
var transitionNotes = map[string]string{
	ReasonSynced:            "The app matches the resource again.",
	ReasonObserved:          "The operator compared the app with the resource again. The Drifted condition says whether they differ.",
	ReasonSyncFailed:        "The app refused some settings. The Ready condition says which.",
	ReasonAppUnreachable:    "The app didn't respond.",
	ReasonUnauthorized:      "The app refused the credentials.",
	ReasonSecretNotFound:    "A Secret the resource uses is missing. The Ready condition names it.",
	ReasonReferenceNotFound: "A resource this one refers to is missing. The Ready condition names it.",
	ReasonInvalidConfig:     "The resource asks for something the operator can't do. The Ready condition says what.",
	ReasonNameConflict:      "Another resource already configures this item.",
}

// emitTransition records a Warning when Ready turns False or its reason
// changes, and a Normal event when it turns True again.
func emitTransition(recorder events.EventRecorder, obj ConfigResource, before *metav1.Condition, ready bool, reason string) {
	if recorder == nil {
		return
	}
	note, ok := transitionNotes[reason]
	if !ok {
		note = "Ready is now " + reason + "."
	}
	switch {
	case !ready && (before == nil || before.Status != metav1.ConditionFalse || before.Reason != reason):
		recorder.Eventf(obj, nil, corev1.EventTypeWarning, reason, "Reconcile", "%s", note)
	case ready && before != nil && before.Status == metav1.ConditionFalse:
		recorder.Eventf(obj, nil, corev1.EventTypeNormal, reason, "Reconcile", "%s", note)
	}
}

// emitDrift records a Warning when Drifted turns True, and a Normal event when
// it turns False again.
func emitDrift(recorder events.EventRecorder, obj ConfigResource, before, after *metav1.Condition) {
	if recorder == nil || after == nil {
		return
	}
	wasDrifted := before != nil && before.Status == metav1.ConditionTrue
	switch {
	case after.Status == metav1.ConditionTrue && !wasDrifted:
		recorder.Eventf(obj, nil, corev1.EventTypeWarning, ReasonDriftDetected, "Observe",
			"The app differs from the resource. The Drifted condition says where.")
	case after.Status == metav1.ConditionFalse && wasDrifted:
		recorder.Eventf(obj, nil, corev1.EventTypeNormal, ReasonNoDriftDetected, "Observe",
			"The app matches the resource again.")
	}
}

// emitOwnershipReset records a Warning when a resource reaches a different
// address than its ownership was recorded at, which leaves what it created
// there to that app. A pass starts over with nothing owned, and a deletion
// removes nothing.
func emitOwnershipReset(recorder events.EventRecorder, obj ConfigResource, recorded ownership, action string) {
	n := count(recorded.managed)
	if recorder == nil || n == 0 {
		return
	}
	items := fmt.Sprintf("%d items", n)
	if n == 1 {
		items = "1 item"
	}
	note := "The resource reaches a different address than %s, so it no longer owns what it created there (%s). Nothing was deleted."
	if action == "Delete" {
		note = "Removed nothing, because what the resource created (%[2]s) is at %[1]s, not at the address it reaches now."
	}
	recorder.Eventf(obj, nil, corev1.EventTypeWarning, ReasonOwnershipReset, action, note, recorded.appURL, items)
}

// emitPruned records one Warning naming items removed from ownership during
// pruning or cleanup. Events that differ only in their note are merged.
func emitPruned(recorder events.EventRecorder, obj ConfigResource, pruned []engine.PrunedResource) {
	if recorder == nil || len(pruned) == 0 {
		return
	}
	lead := "Deleted items the operator created: "
	items := make([]string, 0, len(pruned))
	for _, p := range pruned {
		item := p.Type + "(" + p.Name + ")"
		if p.AlreadyAbsent {
			item += " (already absent)"
			lead = "Removed items from ownership: "
		}
		items = append(items, item)
	}
	recorder.Eventf(obj, nil, corev1.EventTypeWarning, ReasonResourcePruned, "Prune", "%s", itemsNote(lead, items, ", "))
}

// emitReplaced records one Warning naming the items the resource no longer owns
// because someone replaced them in the app.
func emitReplaced(recorder events.EventRecorder, obj ConfigResource, replaced []engine.ReplacedResource, action string) {
	if recorder == nil || len(replaced) == 0 {
		return
	}
	items := make([]string, 0, len(replaced))
	for _, r := range replaced {
		items = append(items, fmt.Sprintf("%s(%s), which had ID %d", r.Type, r.Name, r.ID))
	}
	recorder.Eventf(obj, nil, corev1.EventTypeWarning, ReasonOwnershipReset, action, "%s",
		itemsNote("The app has another item in place of the one the operator created, so the resource no longer owns it: ", items, "; "))
}

// maxEventNote is the longest note, in bytes, the API server accepts on an
// event; it rejects an event with a longer one.
const maxEventNote = 1024

// itemsNote is an event note of lead and the items joined with sep, naming as
// many as fit in maxEventNote and counting the rest.
func itemsNote(lead string, items []string, sep string) string {
	more := ""
	for n := len(items); ; n-- {
		if n < len(items) {
			more = fmt.Sprintf(" and %d more", len(items)-n)
		}
		note := lead + strings.Join(items[:n], sep)
		if len(note)+len(more) <= maxEventNote {
			return note + more
		}
		if n == 1 {
			return strings.ToValidUTF8(note[:maxEventNote-len(more)-3], "") + "..." + more
		}
	}
}

package reconciler

import (
	"cmp"
	"reflect"
	"slices"
	"strings"
	"sync"

	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/kyleseneker/arrchitect/internal/engine"
)

// ownerKey names obj in state the operator keeps between passes: the secrets
// it wrote and ownership no status write has recorded yet. It includes the
// UID, so a resource deleted and created again under the same name starts
// afresh.
func ownerKey(obj client.Object) string {
	return ownerPrefix(obj) + string(obj.GetUID())
}

// ownerPrefix starts the ownerKey of every incarnation of obj.
func ownerPrefix(obj client.Object) string {
	return reflect.TypeOf(obj).Elem().Name() + "/" + obj.GetNamespace() + "/" + obj.GetName() + "/"
}

// ownership is what a resource created and the address of the app it created
// it in.
type ownership struct {
	appURL  string
	managed map[string][]string
}

// unrecorded holds, by ownerKey, the ownership of a pass whose status write
// failed. A resource the operator created but no longer tracks could never be
// pruned or cleaned up, so it stays owned here until a write records it.
var unrecorded = struct {
	sync.Mutex
	owned map[string]ownership
}{owned: map[string]ownership{}}

// owned is what obj owns: the ownership of its last pass if no status write
// has recorded it yet, else what its status records.
func owned(obj ConfigResource) ownership {
	unrecorded.Lock()
	defer unrecorded.Unlock()
	if o, ok := unrecorded.owned[ownerKey(obj)]; ok {
		return ownership{appURL: o.appURL, managed: cloneManaged(o.managed)}
	}
	cs := obj.GetConfigStatus()
	return ownership{appURL: cs.AppURL, managed: cs.GetManagedResources()}
}

// remember keeps the ownership of obj's pass until a status write records it.
func remember(obj ConfigResource, o ownership, recorded bool) {
	unrecorded.Lock()
	defer unrecorded.Unlock()
	if recorded {
		delete(unrecorded.owned, ownerKey(obj))
	} else {
		unrecorded.owned[ownerKey(obj)] = ownership{appURL: o.appURL, managed: cloneManaged(o.managed)}
	}
}

// HandOver makes heir the owner of an item from created, so heir's deletion
// policy applies to it. The next pass over heir records it in its status. An
// heir that owns items at another address adopts this one instead.
func HandOver(from, heir ConfigResource, kind, name string) {
	address, own := from.GetConfigStatus().AppURL, owned(heir)
	if moved(own.appURL, address) {
		return
	}
	items := engine.NewOwnership("", own.managed)
	items.Created(kind, name)
	remember(heir, ownership{appURL: cmp.Or(address, own.appURL), managed: items.Managed()}, false)
}

// forgetOwnership drops what unrecorded holds for every incarnation of obj.
func forgetOwnership(obj client.Object) {
	prefix := ownerPrefix(obj)
	unrecorded.Lock()
	defer unrecorded.Unlock()
	for key := range unrecorded.owned {
		if strings.HasPrefix(key, prefix) {
			delete(unrecorded.owned, key)
		}
	}
}

func cloneManaged(managed map[string][]string) map[string][]string {
	out := make(map[string][]string, len(managed))
	for kind, names := range managed {
		out[kind] = slices.Clone(names)
	}
	return out
}

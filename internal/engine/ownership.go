package engine

import (
	"errors"
	"fmt"
	"slices"

	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/httpapi"
	"github.com/kyleseneker/arrchitect/internal/metrics"
)

// Ownership is what an integration created, by resource type, as recorded in
// status.managedResources. Prune and cleanup only ever delete owned items.
type Ownership struct {
	app      string
	managed  map[string][]string
	ids      map[ownedItem]int
	pruned   []PrunedResource
	replaced []ReplacedResource
}

type ownedItem struct{ kind, name string }

// ReplacedResource is an owned item the app no longer has under the ID it was
// created with. Another item has its name.
type ReplacedResource struct {
	Type, Name string
	ID         int
}

// NewOwnership starts from the ownership a resource's status recorded.
func NewOwnership(app string, managed map[string][]string) *Ownership {
	owned := make(map[string][]string, len(managed))
	for kind, names := range managed {
		owned[kind] = slices.Clone(names)
	}
	return &Ownership{app: app, managed: owned, ids: map[ownedItem]int{}}
}

// Created records an item the operator created.
func (o *Ownership) Created(kind, name string) {
	delete(o.ids, ownedItem{kind, name})
	if !slices.Contains(o.managed[kind], name) {
		o.managed[kind] = append(o.managed[kind], name)
	}
}

// Identify records the ID the app gave an owned item. An item with another ID
// is then never taken for it.
func (o *Ownership) Identify(kind, name string, id int) {
	if id != 0 && slices.Contains(o.managed[kind], name) {
		o.ids[ownedItem{kind, name}] = id
	}
}

// ID is the ID of an owned item, or 0 when it isn't known.
func (o *Ownership) ID(kind, name string) int {
	return o.ids[ownedItem{kind, name}]
}

// DisownReplaced gives up the owned items of kind whose name items holds only
// under other IDs.
func (o *Ownership) DisownReplaced(kind string, items Items) {
	for _, name := range o.Names(kind) {
		if id := o.ID(kind, name); id != 0 && len(items.ids[name]) > 0 && !items.Has(name, id) {
			o.Disown(kind, name)
			o.replaced = append(o.replaced, ReplacedResource{Type: kind, Name: name, ID: id})
		}
	}
}

// Replaced lists what DisownReplaced has given up so far.
func (o *Ownership) Replaced() []ReplacedResource {
	return o.replaced
}

// Owns reports whether the operator created any item of kind. Prune and
// cleanup have nothing to delete in a kind it doesn't own.
func (o *Ownership) Owns(kind string) bool {
	return len(o.managed[kind]) > 0
}

// Names lists the owned items of kind.
func (o *Ownership) Names(kind string) []string {
	return slices.Clone(o.managed[kind])
}

// Disown gives up an item without deleting it.
func (o *Ownership) Disown(kind, name string) {
	delete(o.ids, ownedItem{kind, name})
	o.managed[kind] = slices.DeleteFunc(o.managed[kind], func(n string) bool { return n == name })
	if len(o.managed[kind]) == 0 {
		delete(o.managed, kind)
	}
}

// Candidates lists the owned items of kind that exist but are no longer
// declared. A kind with nothing declared has none, so leaving a list out of a
// resource never empties it.
func (o *Ownership) Candidates(kind string, declared, existing []string) []string {
	if len(declared) == 0 {
		return nil
	}
	return o.owned(kind, declared, existing)
}

// Prune deletes the candidates of kind.
func (o *Ownership) Prune(kind string, declared, existing []string, remove func(name string) error) error {
	return o.delete(kind, o.Candidates(kind, declared, existing), remove, false)
}

// PruneOwned deletes the owned items among names, which the caller found
// nothing declared matches. An item the app refuses to delete is kept and the
// rest are still deleted; the kept items come back as a *KeptError.
func (o *Ownership) PruneOwned(kind string, names []string, remove func(name string) error) error {
	return o.delete(kind, o.owned(kind, nil, names), remove, true)
}

// Cleanup deletes every owned item of kind that exists, for deletionPolicy
// delete. An item the app refuses to delete is kept and the rest are still
// deleted; the kept items come back as a *KeptError.
func (o *Ownership) Cleanup(kind string, existing []string, remove func(name string) error) error {
	return o.delete(kind, o.owned(kind, nil, existing), remove, true)
}

// Managed is the ownership to record in status.
func (o *Ownership) Managed() map[string][]string {
	return o.managed
}

// Pruned lists the items deleted so far.
func (o *Ownership) Pruned() []PrunedResource {
	return o.pruned
}

func (o *Ownership) owned(kind string, declared, existing []string) []string {
	var out []string
	for _, name := range existing {
		if slices.Contains(o.managed[kind], name) && !slices.Contains(declared, name) && !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}

// errAlreadyAbsent is a successful cleanup outcome, but not a mutation.
var errAlreadyAbsent = errors.New("item was already absent")

// delete removes the given items, keeping ownership of any it fails to delete so
// a later pass retries them. With keepRefused, an item the app refuses to
// delete is passed over and returned in a *KeptError.
func (o *Ownership) delete(kind string, names []string, remove func(name string) error, keepRefused bool) error {
	kept := &KeptError{App: o.app}
	for _, name := range names {
		err := remove(name)
		absent := errors.Is(err, errAlreadyAbsent)
		if err != nil && !absent {
			if reason, keep := o.keep(err); keep && keepRefused {
				kept.Kept = append(kept.Kept, KeptResource{Type: kind, Name: name, Reason: reason})
				continue
			}
			deleteErr := fmt.Errorf("deleting %s %q: %w", kind, name, err)
			if len(kept.Kept) > 0 {
				return failure.Join(kept, deleteErr)
			}
			return deleteErr
		}
		o.Disown(kind, name)
		metrics.ResourcesPrunedTotal.WithLabelValues(o.app, kind).Inc()
		o.pruned = append(o.pruned, PrunedResource{Type: kind, Name: name, AlreadyAbsent: absent})
	}
	if len(kept.Kept) > 0 {
		return kept
	}
	return nil
}

// keep reports whether a failed delete is one no retry changes, with the
// reason: the app refused it, or the name is ambiguous.
func (o *Ownership) keep(err error) (string, bool) {
	if reason, refused := Refusal(err); refused {
		return httpapi.AppName(o.app) + " refused to delete it: " + reason, true
	}
	if _, ambiguous := errors.AsType[*ambiguousError](err); ambiguous {
		return err.Error(), true
	}
	return "", false
}

// ambiguousError is an owned name the app holds more than once. The operator
// can't tell which item it created, so it deletes neither.
type ambiguousError struct{ msg string }

func (e *ambiguousError) Error() string { return e.msg }

// KeptError is a cleanup that deleted everything but the items no retry can
// delete: those the app refused, such as a quality profile something still
// uses, and names the app holds more than once.
type KeptError struct {
	App  string
	Kept []KeptResource
}

func (e *KeptError) Error() string {
	return fmt.Sprintf("%s refused to delete %d item(s)", httpapi.AppName(e.App), len(e.Kept))
}

// SplitKept separates what an app refused to delete, which no retry will
// change, from the failures a retry may fix.
func SplitKept(err error) ([]*KeptError, error) {
	var kept []*KeptError
	var rest []error
	var walk func(error)
	walk = func(err error) {
		if err == nil {
			return
		}
		if joined, ok := err.(interface{ Unwrap() []error }); ok {
			for _, e := range joined.Unwrap() {
				walk(e)
			}
			return
		}
		if k, ok := errors.AsType[*KeptError](err); ok {
			kept = append(kept, k)
			return
		}
		rest = append(rest, err)
	}
	walk(err)
	return kept, failure.Join(rest...)
}

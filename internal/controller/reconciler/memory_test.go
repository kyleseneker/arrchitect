package reconciler

import (
	"testing"

	"github.com/stretchr/testify/assert"

	pvrv1alpha1 "github.com/kyleseneker/arrchitect/api/pvr/v1alpha1"
)

// What a pass created stays owned when its status write fails, until a later
// write records it, along with the address it was created at.
func TestOwnershipLastsUntilAStatusWriteRecordsIt(t *testing.T) {
	obj := &pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media", UID: "uid-1"}
	obj.Status.SetManagedResources(map[string][]string{"tags": {"a"}})
	obj.Status.AppURL = "http://old:8989"
	assert.Equal(t, ownership{appURL: "http://old:8989", managed: map[string][]string{"tags": {"a"}}}, owned(obj))

	remember(obj, ownership{appURL: "http://new:8989", managed: map[string][]string{"tags": {"a", "b"}}}, false)
	assert.Equal(t, ownership{appURL: "http://new:8989", managed: map[string][]string{"tags": {"a", "b"}}}, owned(obj),
		"the unrecorded ownership was lost")

	remember(obj, ownership{appURL: "http://new:8989", managed: map[string][]string{"tags": {"a", "b"}}}, true)
	assert.Equal(t, ownership{appURL: "http://old:8989", managed: map[string][]string{"tags": {"a"}}}, owned(obj),
		"a recorded pass reads its status again")
}

func TestRememberedOwnershipIsACopy(t *testing.T) {
	obj := &pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media", UID: "uid-1"}
	managed := map[string][]string{"tags": {"a"}}
	remember(obj, ownership{managed: managed}, false)
	managed["tags"][0] = "changed"
	got := owned(obj)
	got.managed["tags"][0] = "changed again"

	assert.Equal(t, map[string][]string{"tags": {"a"}}, owned(obj).managed)
	forgetOwnership(obj)
}

func TestHandOverAddsToWhatTheHeirOwns(t *testing.T) {
	const address = "http://sonarr:8989"
	for name, tc := range map[string]struct {
		from, heir string
		managed    map[string][]string
		want       ownership
	}{
		"to a resource that never synced": {
			from: address, want: ownership{appURL: address, managed: map[string][]string{"tags": {"a"}}},
		},
		"to one that owns another item": {
			from: address, heir: address, managed: map[string][]string{"tags": {"b"}},
			want: ownership{appURL: address, managed: map[string][]string{"tags": {"b", "a"}}},
		},
		"to one that owns items at another address": {
			from: address, heir: "http://old:8989", managed: map[string][]string{"tags": {"b"}},
			want: ownership{appURL: "http://old:8989", managed: map[string][]string{"tags": {"b"}}},
		},
		"from one that recorded no address": {
			heir: address, want: ownership{appURL: address, managed: map[string][]string{"tags": {"a"}}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			from := &pvrv1alpha1.Sonarr{Name: "from", Namespace: "media", UID: "uid-1"}
			from.Status.AppURL = tc.from
			heir := &pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media", UID: "uid-2"}
			heir.Status.AppURL = tc.heir
			heir.Status.SetManagedResources(tc.managed)

			HandOver(from, heir, "tags", "a")

			assert.Equal(t, tc.want, owned(heir))
			forgetOwnership(heir)
		})
	}
}

func TestARecreatedResourceStartsWithoutTheOldOnesOwnership(t *testing.T) {
	old := &pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media", UID: "first"}
	remember(old, ownership{managed: map[string][]string{"tags": {"a"}}}, false)

	recreated := &pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media", UID: "second"}
	assert.Empty(t, owned(recreated).managed, "a new UID starts from its own status")

	forgetOwnership(&pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media"})
	assert.Empty(t, owned(old).managed, "a deleted resource's ownership is dropped")
}

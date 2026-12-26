package reconciler

import (
	"testing"

	"github.com/stretchr/testify/assert"

	commonv1alpha1 "github.com/kyleseneker/arrchitect/api/common/v1alpha1"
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

func TestUnrecordedOwnershipKeepsTheItemsID(t *testing.T) {
	obj := &pvrv1alpha1.SonarrDownloadClient{Name: t.Name(), Namespace: "media", UID: "uid-1"}
	obj.Status.ID = 5
	assert.Equal(t, obj.Status.ItemStatus, owned(obj).item)

	created := commonv1alpha1.ItemStatus{ID: 7, ManagedIDs: []commonv1alpha1.ManagedID{{Name: "qBittorrent", ID: 7}}}
	remember(obj, ownership{managed: map[string][]string{"downloadClients": {"qBittorrent"}}, item: created}, false)
	assert.Equal(t, created, owned(obj).item, "the ownership was paired with the ID of another item")
	forgetOwnership(obj)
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

func TestARecreatedResourceStartsWithoutTheOldOnesOwnership(t *testing.T) {
	old := &pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media", UID: "first"}
	remember(old, ownership{managed: map[string][]string{"tags": {"a"}}}, false)

	recreated := &pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media", UID: "second"}
	assert.Empty(t, owned(recreated).managed, "a new UID starts from its own status")

	forgetOwnership(&pvrv1alpha1.Sonarr{Name: t.Name(), Namespace: "media"})
	assert.Empty(t, owned(old).managed, "a deleted resource's ownership is dropped")
}

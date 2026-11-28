package reconciler

import "time"

const (
	DefaultReconcileInterval = 5 * time.Minute
	ConditionReady           = "Ready"
	ConditionStalled         = "Stalled"
	ConditionDrifted         = "Drifted"
	ReasonSynced             = "Synced"
	ReasonSyncFailed         = "SyncFailed"
	ReasonAppUnreachable     = "AppUnreachable"
	ReasonUnauthorized       = "Unauthorized"
	ReasonSecretNotFound     = "SecretNotFound"
	ReasonInvalidConfig      = "InvalidConfig"
	ReasonReferenceNotFound  = "ReferenceNotFound"
	ReasonNameConflict       = "NameConflict"
	ReasonDriftDetected      = "DriftDetected"
	ReasonNoDriftDetected    = "NoDriftDetected"
	ReasonObserved           = "Observed"
)

// conditionSyncedRemoved is the condition 0.10 and earlier recorded beside
// Ready. Status writes remove it.
const conditionSyncedRemoved = "Synced"

const (
	ReasonResourcePruned    = "ResourcePruned"
	ReasonResourceKept      = "ResourceKept"
	ReasonCleanupFailed     = "CleanupFailed"
	ReasonFinalizerReleased = "FinalizerReleased"
	ReasonInstanceMissing   = "InstanceMissing"
	ReasonOwnershipReset    = "OwnershipReset"
)

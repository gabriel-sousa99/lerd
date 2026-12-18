package serviceops

import (
	"fmt"

	"github.com/gabriel-sousa99/lerd/internal/config"
)

// SetAutoSnapshotDatabase opts one database into the snapshot schedule by
// itself, or out again, refusing an engine whose preset declares no snapshots.
func SetAutoSnapshotDatabase(service, database string, on bool) error {
	if on && !SnapshotSupported(service, false) {
		return fmt.Errorf("the %q service does not declare database snapshots", service)
	}
	return config.SetAutoSnapshotDatabase(service, database, on)
}

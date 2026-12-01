package model

import "strings"

// WatchedStatuses are the card statuses that make a quiet project count as dormant.
// English and French vaults are both read. The same words are listed in internal/sql/queries/home.sql.
var WatchedStatuses = []string{"in progress", "active", "ongoing", "en cours", "actif"}

// IsWatchedStatus reports whether a card status marks a project that should keep receiving commits.
func IsWatchedStatus(status string) bool {
	status = strings.ToLower(strings.TrimSpace(status))
	for _, watched := range WatchedStatuses {
		if status == watched {
			return true
		}
	}
	return false
}

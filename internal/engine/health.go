package engine

import "time"

// HealthAfterCheck models source availability independently of item freshness.
func HealthAfterCheck(enabled bool, attempt time.Time, lastSuccess *time.Time, success bool, staleAfter time.Duration, now time.Time) SourceState {
	if !enabled {
		return StateDisabled
	}
	if attempt.IsZero() {
		return StateNeverChecked
	}
	if success {
		return StateHealthy
	}
	if lastSuccess == nil {
		return StateFailed
	}
	if now.Sub(*lastSuccess) > staleAfter {
		return StateStale
	}
	return StateDegraded
}

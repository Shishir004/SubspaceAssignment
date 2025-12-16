package stealth

import (
	"time"
)

// ActivityScheduler handles activity scheduling based on business hours
type ActivityScheduler struct {
	startHour int
	endHour   int
	timezone  *time.Location
}

// NewActivityScheduler creates a new activity scheduler
func NewActivityScheduler(startHour, endHour int, timezone string) (*ActivityScheduler, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.UTC // Default to UTC if timezone loading fails
	}

	return &ActivityScheduler{
		startHour: startHour,
		endHour:   endHour,
		timezone:  loc,
	}, nil
}

// IsWithinActivityHours checks if current time is within activity hours
func (as *ActivityScheduler) IsWithinActivityHours() bool {
	now := time.Now().In(as.timezone)
	currentHour := now.Hour()

	if as.startHour <= as.endHour {
		// Normal case: e.g., 9 AM to 5 PM
		return currentHour >= as.startHour && currentHour < as.endHour
	}

	// Wrapping case: e.g., 10 PM to 6 AM
	return currentHour >= as.startHour || currentHour < as.endHour
}

// WaitUntilActivityHours waits until activity hours begin
func (as *ActivityScheduler) WaitUntilActivityHours() time.Duration {
	if as.IsWithinActivityHours() {
		return 0
	}

	now := time.Now().In(as.timezone)
	nextStart := time.Date(now.Year(), now.Month(), now.Day(), as.startHour, 0, 0, 0, as.timezone)

	if nextStart.Before(now) {
		// Next start is tomorrow
		nextStart = nextStart.Add(24 * time.Hour)
	}

	return nextStart.Sub(now)
}

// GetRandomBreakDuration returns a random break duration
func (as *ActivityScheduler) GetRandomBreakDuration() time.Duration {
	// Random break between 5-15 minutes
	minBreak := 5 * time.Minute
	maxBreak := 15 * time.Minute
	diff := maxBreak - minBreak
	return minBreak + time.Duration(time.Now().UnixNano()%int64(diff))
}


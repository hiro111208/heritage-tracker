package domain

import "time"

// VisitedSite is a catalogue property marked visited by one user.
type VisitedSite struct {
	Site
	VisitedAt time.Time
}

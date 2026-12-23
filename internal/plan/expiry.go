package plan

import (
	"fmt"
	"time"
)

// ExpiredError says that a plan has expired, and when.
type ExpiredError struct {
	// At is the plan's expiry.
	At time.Time
}

func (e *ExpiredError) Error() string {
	return fmt.Sprintf("plan: expired at %s", e.At.UTC().Format(timeLayout))
}

// Expired returns an *ExpiredError if the plan has expired at now: from its
// expiry on, no host accepts it (ADR 0048). A host also judges the plan's
// lifetime from when it first recorded the plan, which is its own work.
func (plan Plan) Expired(now time.Time) error {
	if now.Before(plan.ExpiresAt.Time) {
		return nil
	}
	return &ExpiredError{At: plan.ExpiresAt.Time}
}

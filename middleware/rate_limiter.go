
package middleware

import "time"

// ============================================================
// Actions
// ============================================================

type Action string

const (
	ActionSearch       Action = "search"
	ActionViewComments Action = "view_comments"
	ActionTopTeachers  Action = "top_teachers"
	ActionSubmitComment Action = "submit_comment"
	ActionSubmitRating Action = "submit_rating"
)

// ============================================================
// Rate Limit Rules
// ============================================================

type Rule struct {
	Limit  int
	Window time.Duration
}

// ============================================================
// New Rate Limiter
// ============================================================

func NewRateLimiter() *RateLimiter {
	rules := map[Action]Rule{
		ActionSearch: {
			Limit:  15,
			Window: time.Minute,
		},

		ActionViewComments: {
			Limit:  30,
			Window: time.Minute,
		},

		ActionTopTeachers: {
			Limit:  10,
			Window: time.Minute,
		},

		ActionSubmitComment: {
			Limit:  15,
			Window: time.Hour,
		},

		ActionSubmitRating: {
			Limit:  8,
			Window: time.Hour,
		},
	}

	return newRateLimiter(rules)
}

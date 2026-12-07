
package middleware

import (
	"sync"
	"time"
)

// ============================================================
// Rate Limiter
// ============================================================

type RateLimiter struct {
	mu          sync.Mutex
	requests    map[rateLimitKey][]time.Time
	rules       map[Action]Rule
	lastCleanup time.Time
}

type rateLimitKey struct {
	UserID int64
	Action Action
}

// ============================================================
// Constructor
// ============================================================

func newRateLimiter(rules map[Action]Rule) *RateLimiter {
	return &RateLimiter{
		requests:    make(map[rateLimitKey][]time.Time),
		rules:       rules,
		lastCleanup: time.Now(),
	}
}

// ============================================================
// Allow Request
// ============================================================

func (rl *RateLimiter) Allow(
	userID int64,
	action Action,
) (bool, time.Duration) {

	rl.mu.Lock()
	defer rl.mu.Unlock()

	rule, exists := rl.rules[action]

	if !exists || rule.Limit <= 0 || rule.Window <= 0 {
		return true, 0
	}

	now := time.Now()

	key := rateLimitKey{
		UserID: userID,
		Action: action,
	}

	// Remove expired requests for this user and action.
	cutoff := now.Add(-rule.Window)

	validRequests := rl.requests[key][:0]

	for _, requestTime := range rl.requests[key] {
		if requestTime.After(cutoff) {
			validRequests = append(validRequests, requestTime)
		}
	}

	rl.requests[key] = validRequests

	// Check request limit.
	if len(validRequests) >= rule.Limit {
		retryAfter := validRequests[0].Add(rule.Window).Sub(now)

		if retryAfter < 0 {
			retryAfter = 0
		}

		return false, retryAfter
	}

	// Register new request.
	rl.requests[key] = append(
		rl.requests[key],
		now,
	)

	// Periodic cleanup to prevent memory growth.
	if now.Sub(rl.lastCleanup) >= 5*time.Minute {
		rl.cleanup(now)
	}

	return true, 0
}

// ============================================================
// Cleanup Expired Entries
// ============================================================

func (rl *RateLimiter) cleanup(now time.Time) {
	for key, requests := range rl.requests {
		rule, exists := rl.rules[key.Action]

		if !exists {
			delete(rl.requests, key)
			continue
		}

		cutoff := now.Add(-rule.Window)

		validRequests := requests[:0]

		for _, requestTime := range requests {
			if requestTime.After(cutoff) {
				validRequests = append(
					validRequests,
					requestTime,
				)
			}
		}

		if len(validRequests) == 0 {
			delete(rl.requests, key)
		} else {
			rl.requests[key] = validRequests
		}
	}

	rl.lastCleanup = now
}

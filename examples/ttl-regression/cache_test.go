package cache

import (
	"testing"
	"time"
)

func TestDoesNotServeAtExpiry(t *testing.T) {
	now := time.Unix(0, 0)
	expiresAt := now.Add(30 * time.Minute)
	c := cache{now: func() time.Time { return now }}

	const payload = "payload"
	c.put(payload)

	now = expiresAt.Add(-time.Nanosecond)
	if got, hit := c.get(); !hit || got != payload {
		t.Fatalf("before expiry: get() = (%q, %t), want (%q, true)", got, hit, payload)
	}

	now = expiresAt
	if got, hit := c.get(); hit {
		t.Fatalf("at expiry: got a cache hit for %q", got)
	}
}

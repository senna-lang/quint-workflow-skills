package cache

import "time"

const productionTTL = 30 * time.Minute

type cache struct {
	now       func() time.Time
	value     string
	expiresAt time.Time
	hasValue  bool
}

func (c *cache) put(value string) {
	c.value = value
	c.expiresAt = c.now().Add(productionTTL)
	c.hasValue = true
}

func (c *cache) get() (string, bool) {
	if !c.hasValue || !c.now().Before(c.expiresAt) {
		return "", false
	}
	return c.value, true
}

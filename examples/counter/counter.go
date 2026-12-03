package counter

type counter struct {
	value int
}

func newCounter() counter {
	return counter{}
}

func (c *counter) step() bool {
	if c.value >= 3 {
		return false
	}
	c.value++
	return true
}

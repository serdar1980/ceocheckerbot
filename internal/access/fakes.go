package access

import "context"

// StaticChecker — подмена проверки права.
type StaticChecker struct {
	Allow bool
	Err   error
	Calls int
}

func (c *StaticChecker) CanEdit(context.Context, string) (bool, error) {
	c.Calls++
	return c.Allow, c.Err
}

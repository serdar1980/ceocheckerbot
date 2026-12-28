package access

import "context"

// StaticChecker — подмена проверки права.
type StaticChecker struct {
	Allow bool
	Err   error
}

func (c *StaticChecker) CanEdit(context.Context, string) (bool, error) {
	return c.Allow, c.Err
}

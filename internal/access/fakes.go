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

// CountingRequester — подмена браузера. Считает запросы доступа.
type CountingRequester struct {
	N   int
	Err error
}

func (r *CountingRequester) RequestEdit(context.Context, string) error {
	r.N++
	return r.Err
}

func (r *CountingRequester) Calls() int {
	return r.N
}

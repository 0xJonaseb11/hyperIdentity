package sanctions

import "context"

type Checker interface {
	Check(ctx context.Context, req CheckRequest) (*CheckResult, error)
}

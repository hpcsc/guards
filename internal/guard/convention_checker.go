package guard

import "context"

type ConventionChecker interface {
	Check(ctx context.Context, source Source) ([]Finding, error)
}

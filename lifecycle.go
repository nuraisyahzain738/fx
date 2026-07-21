package fx

import (
	"context"
	"go.uber.org/multierr"
)

// Stop executes all OnStop hooks in reverse order of registration.
// It ensures that all hooks are attempted even if one returns an error.
func (l *Lifecycle) Stop(ctx context.Context) error {
	var errs error
	for i := len(l.hooks) - 1; i >= 0; i-- {
		hook := l.hooks[i]
		if err := hook.OnStop(ctx); err != nil {
			errs = multierr.Append(errs, err)
		}
	}
	return errs
}
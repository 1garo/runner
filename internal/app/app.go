package app

import "context"

// Run dispatches to the requested runtime mode.
func Run(ctx context.Context, mode string) error {
	switch mode {
	case "serve":
		return runServe(ctx)
	case "worker":
		return runWorker(ctx)
	case "all":
		return runAll(ctx)
	default:
		return runServe(ctx)
	}
}
